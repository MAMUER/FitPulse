-- ===================== Статус генерации плана =====================
-- Отслеживает состояние авто-/ручной генерации месячного плана
-- пользователя: pending / generating / ready / failed.
-- Используется для карточки состояния плана на /training и /nutrition,
-- а также для защиты от спама (кулдаун 24 часа на повторную генерацию).
-- Примечание: литерал 'pending' повторяется в DEFAULT, CHECK и частичном
-- индексе. PostgreSQL DDL не поддерживает константы для значений по
-- умолчанию и предикатов индексов, поэтому дублирование неизбежно.
-- NOSONAR
CREATE TABLE IF NOT EXISTS plan_generations (
    id              UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    user_id         UUID NOT NULL REFERENCES users(id) ON DELETE CASCADE,
    status          VARCHAR(20) NOT NULL DEFAULT 'pending'
                    CHECK (status IN ('pending', 'generating', 'ready', 'failed')),
    plan_id         UUID REFERENCES training_plans(id) ON DELETE SET NULL,
    generated_at    TIMESTAMPTZ,
    next_update_at  TIMESTAMPTZ,
    error_message   TEXT,
    created_at      TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    updated_at      TIMESTAMPTZ NOT NULL DEFAULT NOW()
);

CREATE INDEX IF NOT EXISTS idx_plan_generations_user ON plan_generations(user_id);
CREATE INDEX IF NOT EXISTS idx_plan_generations_user_status
    ON plan_generations(user_id, status);
-- Только одна активная генерация на пользователя в момент времени.
CREATE UNIQUE INDEX IF NOT EXISTS uq_plan_generations_user_active
    ON plan_generations(user_id)
    WHERE status IN ('pending', 'generating', 'ready');

-- Дата следующего возможного обновления (ручная кнопка "Обновить сейчас" с кулдауном 24ч).
CREATE OR REPLACE FUNCTION touch_plan_generation(
    p_user_id UUID,
    p_status VARCHAR,
    p_plan_id UUID,
    p_generated_at TIMESTAMPTZ,
    p_next_update_at TIMESTAMPTZ,
    p_error_message TEXT
) RETURNS UUID AS $$
DECLARE
    v_id UUID;
    v_next TIMESTAMPTZ;
BEGIN
    v_next := COALESCE(p_next_update_at, NOW() + INTERVAL '24 hours');

    INSERT INTO plan_generations (user_id, status, plan_id, generated_at, next_update_at, error_message, updated_at)
    VALUES (p_user_id, p_status, p_plan_id, p_generated_at, v_next, p_error_message, NOW())
    RETURNING id INTO v_id;

    RETURN v_id;
END;
$$ LANGUAGE plpgsql;
