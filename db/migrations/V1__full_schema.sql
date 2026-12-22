-- ===================== Расширения =====================
CREATE EXTENSION IF NOT EXISTS "uuid-ossp";
CREATE EXTENSION IF NOT EXISTS pgcrypto;
CREATE EXTENSION IF NOT EXISTS pgsodium;

-- ============ Совместимость с pgsodium AEGIS-256 ============
CREATE OR REPLACE FUNCTION pgsodium.crypto_aead_aegis256_encrypt(
    message text,
    additional text,
    key_id bigint,
    nonce bytea
) RETURNS bytea
LANGUAGE sql
IMMUTABLE
AS $$
    SELECT pgsodium.crypto_aead_ietf_encrypt(
        convert_to(message, 'UTF8'),
        convert_to(additional, 'UTF8'),
        nonce,
        key_id
    );
$$;

CREATE OR REPLACE FUNCTION pgsodium.crypto_aead_aegis256_decrypt(
    message bytea,
    additional text,
    key_id bigint,
    nonce bytea
) RETURNS bytea
LANGUAGE sql
IMMUTABLE
AS $$
    SELECT pgsodium.crypto_aead_ietf_decrypt(
        message,
        convert_to(additional, 'UTF8'),
        nonce,
        key_id
    );
$$;

-- ===================== Пользователи и аутентификация =====================
CREATE TABLE IF NOT EXISTS users (
    id                      UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    email_encrypted         BYTEA,
    email_nonce             BYTEA,
    email_hash              VARCHAR(64) UNIQUE,
    password_hash           VARCHAR(255), 
    full_name_encrypted     BYTEA,
    full_name_nonce         BYTEA,
    full_name_hash          VARCHAR(64),
    nickname_encrypted      BYTEA,
    nickname_nonce          BYTEA,
    nickname_hash           VARCHAR(64),
    profile_photo_url       VARCHAR(500),
    profile_photo_url_encrypted BYTEA,
    profile_photo_url_nonce BYTEA,
    role                    VARCHAR(50) NOT NULL DEFAULT 'client'
                                CHECK (role IN ('client', 'admin')),
    email_confirmed         BOOLEAN NOT NULL DEFAULT FALSE,
    provider                VARCHAR(50) NOT NULL DEFAULT 'local',
    external_id             VARCHAR(255),
    totp_secret_encrypted   BYTEA,
    totp_enabled            BOOLEAN NOT NULL DEFAULT FALSE,
    totp_backup_codes_hash  TEXT[],
    totp_backup_codes_remaining INT NOT NULL DEFAULT 0,
    is_active               BOOLEAN NOT NULL DEFAULT TRUE,
    created_at              TIMESTAMPTZ DEFAULT NOW(),
    updated_at              TIMESTAMPTZ DEFAULT NOW()
);

CREATE INDEX IF NOT EXISTS idx_users_email_hash ON users(email_hash);
CREATE INDEX IF NOT EXISTS idx_users_role ON users(role);
CREATE INDEX IF NOT EXISTS idx_users_totp_enabled ON users(totp_enabled) WHERE totp_enabled = TRUE;
CREATE INDEX IF NOT EXISTS idx_users_full_name_hash ON users(full_name_hash);
CREATE INDEX IF NOT EXISTS idx_users_nickname_hash ON users(nickname_hash);
CREATE INDEX IF NOT EXISTS idx_users_is_active ON users(is_active);
CREATE UNIQUE INDEX IF NOT EXISTS idx_users_provider_external ON users(provider, external_id) WHERE external_id IS NOT NULL;

-- ===================== Подтверждения email =====================
CREATE TABLE IF NOT EXISTS email_verifications (
    id              UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    user_id         UUID NOT NULL REFERENCES users(id) ON DELETE CASCADE,
    email_encrypted BYTEA,
    email_nonce     BYTEA,
    email_hash      VARCHAR(64),
    token           VARCHAR(255) UNIQUE NOT NULL,
    token_encrypted BYTEA,
    token_nonce     BYTEA,
    expires_at      TIMESTAMPTZ NOT NULL,
    used            BOOLEAN NOT NULL DEFAULT FALSE,
    created_at      TIMESTAMPTZ DEFAULT NOW()
);

CREATE INDEX IF NOT EXISTS idx_email_verifications_token ON email_verifications(token);
CREATE INDEX IF NOT EXISTS idx_email_verifications_user ON email_verifications(user_id);

-- ===================== Токены обновления =====================
CREATE TABLE IF NOT EXISTS refresh_tokens (
    id              UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    token_hash      VARCHAR(64) UNIQUE NOT NULL,
    token_encrypted BYTEA,
    token_nonce     BYTEA,
    user_id         UUID NOT NULL REFERENCES users(id) ON DELETE CASCADE,
    expires_at      TIMESTAMPTZ NOT NULL,
    revoked         BOOLEAN NOT NULL DEFAULT FALSE,
    created_at      TIMESTAMPTZ DEFAULT NOW()
);

CREATE INDEX IF NOT EXISTS idx_refresh_tokens_user ON refresh_tokens(user_id);
CREATE INDEX IF NOT EXISTS idx_refresh_tokens_expires ON refresh_tokens(expires_at);
CREATE INDEX IF NOT EXISTS idx_refresh_tokens_token_hash ON refresh_tokens(token_hash);

-- ===================== Коды приглашений =====================
CREATE TABLE IF NOT EXISTS invite_codes (
    id          UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    code        VARCHAR(100) UNIQUE NOT NULL,
    role        VARCHAR(50) NOT NULL DEFAULT 'admin',
    specialty   VARCHAR(100),
    max_uses    INT NOT NULL DEFAULT 1,
    created_by  UUID REFERENCES users(id) ON DELETE SET NULL,
    expires_at  TIMESTAMPTZ,
    is_active   BOOLEAN NOT NULL DEFAULT TRUE,
    created_at  TIMESTAMPTZ DEFAULT NOW()
);

CREATE TABLE IF NOT EXISTS invite_code_uses (
    id              UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    invite_code_id  UUID NOT NULL REFERENCES invite_codes(id) ON DELETE CASCADE,
    user_id         UUID REFERENCES users(id) ON DELETE SET NULL,
    used_at         TIMESTAMPTZ DEFAULT NOW()
);

CREATE INDEX IF NOT EXISTS idx_invite_code_uses_code ON invite_code_uses(invite_code_id);
CREATE INDEX IF NOT EXISTS idx_invite_code_uses_user ON invite_code_uses(user_id);

-- ===================== Профили =====================
CREATE TABLE IF NOT EXISTS user_profiles (
    user_id         UUID PRIMARY KEY REFERENCES users(id) ON DELETE CASCADE,
    age             INT CHECK (age IS NULL OR (age >= 0 AND age <= 150)),
    gender          VARCHAR(10) CHECK (gender IS NULL OR gender IN ('male', 'female', 'other')),
    height_cm       INT CHECK (height_cm IS NULL OR (height_cm >= 50 AND height_cm <= 300)),
    weight_kg       DECIMAL(5,2) CHECK (weight_kg IS NULL OR (weight_kg >= 1 AND weight_kg <= 500)),
    fitness_level   VARCHAR(50) CHECK (fitness_level IS NULL OR fitness_level IN ('beginner', 'intermediate', 'advanced')),
    nutrition       TEXT,
    sleep_hours     REAL CHECK (sleep_hours IS NULL OR (sleep_hours >= 0 AND sleep_hours <= 24)),
    survey_data     JSONB DEFAULT '{}'::jsonb,
    survey_completed BOOLEAN NOT NULL DEFAULT FALSE,
    survey_completed_at TIMESTAMPTZ,
    ai_assistant_enabled BOOLEAN NOT NULL DEFAULT FALSE,
    created_at      TIMESTAMPTZ DEFAULT NOW(),
    updated_at      TIMESTAMPTZ DEFAULT NOW()
);

CREATE INDEX IF NOT EXISTS idx_user_profiles_survey_data
    ON user_profiles USING GIN (survey_data);

CREATE TABLE IF NOT EXISTS user_goals (
    user_id     UUID NOT NULL REFERENCES users(id) ON DELETE CASCADE,
    goal        VARCHAR(100) NOT NULL,
    created_at  TIMESTAMPTZ DEFAULT NOW(),
    PRIMARY KEY (user_id, goal)
);

CREATE TABLE IF NOT EXISTS user_contraindications (
    user_id         UUID NOT NULL REFERENCES users(id) ON DELETE CASCADE,
    contraindication VARCHAR(255) NOT NULL,
    created_at      TIMESTAMPTZ DEFAULT NOW(),
    PRIMARY KEY (user_id, contraindication)
);

-- ===================== Биометрика =====================
CREATE TABLE IF NOT EXISTS devices (
    id              UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    user_id         UUID NOT NULL REFERENCES users(id) ON DELETE CASCADE,
    device_type     VARCHAR(50) NOT NULL,
    device_name     VARCHAR(100),
    token           VARCHAR(255) UNIQUE NOT NULL,
    is_connected    BOOLEAN NOT NULL DEFAULT TRUE,
    last_sync       TIMESTAMPTZ,
    created_at      TIMESTAMPTZ DEFAULT NOW()
);

CREATE INDEX IF NOT EXISTS idx_devices_user ON devices(user_id);

-- ===================== Биометрия =====================
CREATE TABLE IF NOT EXISTS biometric_data (
    id          UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    user_id     UUID NOT NULL REFERENCES users(id) ON DELETE CASCADE,
    metric_type VARCHAR(50) NOT NULL,
    value       DOUBLE PRECISION NOT NULL CHECK (value >= 0),
    timestamp   TIMESTAMPTZ NOT NULL,
    device_type VARCHAR(50),
    source      VARCHAR(100) NOT NULL DEFAULT 'unknown',  -- NOSONAR: S1192
    created_at  TIMESTAMPTZ DEFAULT NOW(),
    CONSTRAINT biometric_data_source_check CHECK (source IN (
        'apple_health', 'garmin', 'health_connect', 'open_wearables',
        'fitbit', 'withings', 'manual', 'unknown'  -- NOSONAR: S1192
    ))
);

CREATE INDEX IF NOT EXISTS idx_biometric_user_metric_time ON biometric_data(user_id, metric_type, timestamp, source);
CREATE INDEX IF NOT EXISTS idx_biometric_timestamp ON biometric_data(timestamp);
CREATE UNIQUE INDEX IF NOT EXISTS uq_biometric_data_dedup
    ON biometric_data(user_id, metric_type, "timestamp", source);

CREATE TABLE IF NOT EXISTS device_ingest_log (
    id          UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    device_id   UUID NOT NULL REFERENCES devices(id) ON DELETE CASCADE,
    metric_type VARCHAR(50) NOT NULL,
    timestamp   TIMESTAMPTZ NOT NULL,
    quality     VARCHAR(20) DEFAULT 'good',
    created_at  TIMESTAMPTZ DEFAULT NOW()
);

CREATE INDEX IF NOT EXISTS idx_ingest_log_device_time ON device_ingest_log(device_id, timestamp);

-- ===================== Тренировки =====================
CREATE TABLE IF NOT EXISTS training_plans (
    id                  UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    user_id             UUID NOT NULL REFERENCES users(id) ON DELETE CASCADE,
    name                VARCHAR(255),
    classification      VARCHAR(255),
    training_goal       VARCHAR(50) CHECK (training_goal IS NULL OR training_goal IN (
        'weight_loss', 'muscle_gain', 'endurance', 'strength', 'flexibility', 'general_fitness',
        'recovery', 'endurance_e1e2', 'threshold_e3', 'strength_hiit'
    )),
    training_location   VARCHAR(50) CHECK (training_location IS NULL OR training_location IN ('home', 'gym', 'pool', 'outdoor')),
    available_time      VARCHAR(20) CHECK (available_time IS NULL OR available_time IN ('morning', 'afternoon', 'evening')),
    duration_weeks      INT CHECK (duration_weeks IS NULL OR (duration_weeks > 0 AND duration_weeks <= 52)),
    template_version    VARCHAR(50) DEFAULT 'v1',
    generated_at        TIMESTAMPTZ DEFAULT NOW(),
    start_date          DATE,
    end_date            DATE,
    status              VARCHAR(50) DEFAULT 'active' CHECK (status IN ('active', 'completed', 'cancelled', 'paused')),
    available_days      INTEGER[],
    plan_data           JSONB,
    updated_at          TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    created_at          TIMESTAMPTZ DEFAULT NOW()
);

CREATE INDEX IF NOT EXISTS idx_training_plans_user ON training_plans(user_id);
CREATE INDEX IF NOT EXISTS idx_training_plans_status ON training_plans(user_id, status);
CREATE INDEX IF NOT EXISTS idx_training_plans_classification ON training_plans(classification);

CREATE TABLE IF NOT EXISTS training_plan_weeks (
    id                      UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    training_plan_id        UUID NOT NULL REFERENCES training_plans(id) ON DELETE CASCADE,
    week_number             INT NOT NULL CHECK (week_number > 0),
    total_training_days     INT DEFAULT 0,
    total_duration_minutes  INT DEFAULT 0,
    average_intensity       DECIMAL(3,2),
    UNIQUE (training_plan_id, week_number)
);

CREATE TABLE IF NOT EXISTS training_plan_days (
    id                      UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    week_id                 UUID NOT NULL REFERENCES training_plan_weeks(id) ON DELETE CASCADE,
    day_of_week             INT NOT NULL CHECK (day_of_week >= 0 AND day_of_week <= 6),
    training_date           DATE,
    training_type           VARCHAR(50),
    is_rest_day             BOOLEAN NOT NULL DEFAULT FALSE,
    total_duration_minutes  INT,
    intensity_level         DECIMAL(3,2),
    notes                   TEXT
);

CREATE TABLE IF NOT EXISTS training_exercises (
    id              UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    day_id          UUID NOT NULL REFERENCES training_plan_days(id) ON DELETE CASCADE,
    exercise_name   VARCHAR(255) NOT NULL,
    duration_minutes INT,
    intensity       DECIMAL(3,2),
    sets            INT,
    reps            INT,
    rest_seconds    INT DEFAULT 60,
    description     TEXT,
    video_url       VARCHAR(500),
    sort_order      INT NOT NULL DEFAULT 0
);

CREATE INDEX IF NOT EXISTS idx_exercises_day ON training_exercises(day_id);

CREATE TABLE IF NOT EXISTS workout_completions (
    id                  UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    user_id             UUID NOT NULL REFERENCES users(id) ON DELETE CASCADE,
    training_plan_id    UUID REFERENCES training_plans(id) ON DELETE CASCADE,
    workout_id          VARCHAR(100) NOT NULL,
    scheduled_date      DATE DEFAULT CURRENT_DATE,
    completed           BOOLEAN DEFAULT FALSE,
    completed_at        TIMESTAMPTZ,
    feedback            TEXT,
    rating              INT CHECK (rating IS NULL OR (rating >= 1 AND rating <= 5)),
    created_at          TIMESTAMPTZ DEFAULT NOW()
);

CREATE INDEX IF NOT EXISTS idx_workout_completions_user ON workout_completions(user_id);
CREATE INDEX IF NOT EXISTS idx_workout_completions_plan ON workout_completions(training_plan_id);

-- ===================== Достижения =====================
CREATE TABLE IF NOT EXISTS achievements (
    id          UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    code        VARCHAR(50) UNIQUE NOT NULL,
    name        VARCHAR(255) NOT NULL,
    description TEXT,
    criteria    JSONB,
    icon_url    VARCHAR(255),
    created_at  TIMESTAMPTZ DEFAULT NOW()
);

CREATE TABLE IF NOT EXISTS user_achievements (
    user_id         UUID NOT NULL REFERENCES users(id) ON DELETE CASCADE,
    achievement_id  UUID NOT NULL REFERENCES achievements(id) ON DELETE CASCADE,
    earned_at       TIMESTAMPTZ DEFAULT NOW(),
    PRIMARY KEY (user_id, achievement_id)
);

INSERT INTO achievements (code, name, description, criteria, icon_url) VALUES
    ('first_workout',  'Первый шаг',  'Первая завершенная тренировка',  '{"type": "workout_count", "threshold": 1}', '/icons/first_workout.png'),
    ('ten_workouts',   'Десятка',     '10 завершенных тренировок',      '{"type": "workout_count", "threshold": 10}', '/icons/ten_workouts.png'),
    ('fifty_workouts', 'Полтинник',   '50 завершенных тренировок',      '{"type": "workout_count", "threshold": 50}', '/icons/fifty_workouts.png'),
    ('hundred_days',   'Сто дней',    '100 дней активности',            '{"type": "active_days", "threshold": 100}', '/icons/hundred_days.png'),
    ('master_sport',   'Мастер спорта', '1000 завершенных тренировок',   '{"type": "workout_count", "threshold": 1000}', '/icons/master_sport.png'),
    ('streak_7',       'Неделя подряд', '7 дней подряд с тренировками',  '{"type": "streak_days", "threshold": 7}', '/icons/streak_7.png'),
    ('streak_30',      'Месяц подряд',  '30 дней подряд с тренировками', '{"type": "streak_days", "threshold": 30}', '/icons/streak_30.png'),
    ('first_meal',     'Первый приём пищи', 'Первый записанный приём пищи', '{"type": "nutrition_count", "threshold": 1}', '/icons/first_meal.png'),
    ('first_friend',   'Первый друг',   'Первый принятый запрос в друзья', '{"type": "friend_count", "threshold": 1}', '/icons/first_friend.png')
ON CONFLICT (code) DO UPDATE SET
    name = EXCLUDED.name,
    description = EXCLUDED.description,
    criteria = EXCLUDED.criteria,
    icon_url = EXCLUDED.icon_url;

-- ===================== Показатели здоровья =====================
CREATE TABLE IF NOT EXISTS user_health_conditions (
    id              UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    user_id         UUID NOT NULL REFERENCES users(id) ON DELETE CASCADE,
    condition_type  VARCHAR(50) NOT NULL CHECK (condition_type IN ('allergy','disease','disability','other')),
    condition_name  VARCHAR(255) NOT NULL,
    severity        VARCHAR(50) CHECK (severity IS NULL OR severity IN ('mild','moderate','severe')),
    diagnosed_at    DATE,
    is_active       BOOLEAN NOT NULL DEFAULT TRUE,
    notes           TEXT,
    created_at      TIMESTAMPTZ DEFAULT NOW(),
    updated_at      TIMESTAMPTZ DEFAULT NOW(),
    UNIQUE (user_id, condition_type, condition_name)
);

CREATE INDEX IF NOT EXISTS idx_user_health_conditions_user ON user_health_conditions(user_id);

CREATE TABLE IF NOT EXISTS user_body_composition (
    id                      UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    user_id                 UUID NOT NULL REFERENCES users(id) ON DELETE CASCADE,
    recorded_at             TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    weight_kg               NUMERIC(5,2) CHECK (weight_kg IS NULL OR (weight_kg >= 1 AND weight_kg <= 500)),
    height_cm               INT CHECK (height_cm IS NULL OR (height_cm >= 50 AND height_cm <= 300)),
    bmi                     NUMERIC(4,2),
    body_fat_percentage     NUMERIC(4,2) CHECK (body_fat_percentage IS NULL OR (body_fat_percentage >= 1 AND body_fat_percentage <= 100)),
    muscle_mass_percentage  NUMERIC(4,2) CHECK (muscle_mass_percentage IS NULL OR (muscle_mass_percentage >= 1 AND muscle_mass_percentage <= 100)),
    bone_mass_percentage    NUMERIC(4,2) CHECK (bone_mass_percentage IS NULL OR (bone_mass_percentage >= 1 AND bone_mass_percentage <= 100)),
    water_percentage        NUMERIC(4,2) CHECK (water_percentage IS NULL OR (water_percentage >= 1 AND water_percentage <= 100)),
    visceral_fat_rating     INT CHECK (visceral_fat_rating IS NULL OR (visceral_fat_rating >= 1 AND visceral_fat_rating <= 59)),
    metabolic_age           INT CHECK (metabolic_age IS NULL OR (metabolic_age >= 10 AND metabolic_age <= 100)),
    source                  VARCHAR(50) NOT NULL DEFAULT 'manual' CHECK (source IN ('apple_health', 'garmin', 'health_connect', 'open_wearables', 'fitbit', 'withings', 'manual', 'unknown')),  -- NOSONAR: S1192
    created_at              TIMESTAMPTZ DEFAULT NOW()
);

CREATE INDEX IF NOT EXISTS idx_user_body_composition_user ON user_body_composition(user_id, recorded_at DESC);

CREATE TABLE IF NOT EXISTS user_menstrual_cycles (
    id              UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    user_id         UUID NOT NULL REFERENCES users(id) ON DELETE CASCADE,
    cycle_start_date DATE NOT NULL,
    cycle_end_date   DATE,
    flow_intensity   VARCHAR(50) CHECK (flow_intensity IS NULL OR flow_intensity IN ('none','light','medium','heavy')),
    notes            TEXT,
    created_at       TIMESTAMPTZ DEFAULT NOW(),
    updated_at       TIMESTAMPTZ DEFAULT NOW(),
    CONSTRAINT chk_cycle_dates CHECK (cycle_end_date IS NULL OR cycle_end_date >= cycle_start_date)
);

CREATE TABLE IF NOT EXISTS user_menstrual_symptoms (
    id          UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    cycle_id    UUID NOT NULL REFERENCES user_menstrual_cycles(id) ON DELETE CASCADE,
    symptom     VARCHAR(100) NOT NULL,
    severity    VARCHAR(50) CHECK (severity IS NULL OR severity IN ('mild','moderate','severe')),
    created_at  TIMESTAMPTZ DEFAULT NOW()
);

CREATE TABLE IF NOT EXISTS user_menstrual_moods (
    id          UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    cycle_id    UUID NOT NULL REFERENCES user_menstrual_cycles(id) ON DELETE CASCADE,
    mood        VARCHAR(100) NOT NULL,
    created_at  TIMESTAMPTZ DEFAULT NOW()
);

CREATE INDEX IF NOT EXISTS idx_user_menstrual_cycles_user ON user_menstrual_cycles(user_id, cycle_start_date DESC);
CREATE INDEX IF NOT EXISTS idx_user_menstrual_symptoms_cycle ON user_menstrual_symptoms(cycle_id);
CREATE INDEX IF NOT EXISTS idx_user_menstrual_moods_cycle ON user_menstrual_moods(cycle_id);

-- ===================== Журналы классификатора =====================
CREATE TABLE IF NOT EXISTS classifier_logs (
    id              UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    user_id         UUID NOT NULL REFERENCES users(id) ON DELETE CASCADE,
    input_features  JSONB NOT NULL,
    predicted_class VARCHAR(50) NOT NULL,
    confidence      REAL NOT NULL,
    actual_class    VARCHAR(50),
    feedback_rating INT CHECK (feedback_rating IS NULL OR (feedback_rating >= 1 AND feedback_rating <= 5)),
    source          VARCHAR(50) NOT NULL DEFAULT 'rule-based',
    created_at      TIMESTAMPTZ DEFAULT NOW()
);

CREATE INDEX IF NOT EXISTS idx_classifier_logs_user ON classifier_logs(user_id, created_at);

-- ===================== Одноразовые идентификаторы вебхуков =====================
CREATE TABLE IF NOT EXISTS webhook_nonces (
    user_id UUID NOT NULL REFERENCES users(id) ON DELETE CASCADE,
    nonce UUID NOT NULL,
    created_at TIMESTAMP NOT NULL DEFAULT NOW(),
    PRIMARY KEY (user_id, nonce)
);

CREATE OR REPLACE FUNCTION purge_old_webhook_nonces()
RETURNS void AS $$
BEGIN
    DELETE FROM webhook_nonces
    WHERE created_at < NOW() - INTERVAL '1 hour';
END;
$$ LANGUAGE plpgsql;

-- ===================== Представления =====================
CREATE OR REPLACE VIEW invite_code_stats AS
SELECT
    ic.id,
    ic.code,
    ic.role,
    ic.specialty,
    ic.max_uses,
    COUNT(icu.id) AS used_count,
    ic.is_active,
    ic.expires_at,
    ic.created_at
FROM invite_codes ic
LEFT JOIN invite_code_uses icu ON icu.invite_code_id = ic.id
GROUP BY ic.id, ic.code, ic.role, ic.specialty, ic.max_uses, ic.is_active, ic.expires_at, ic.created_at;

CREATE OR REPLACE VIEW user_profiles_with_goals AS
SELECT
    up.user_id,
    up.age,
    up.gender,
    up.height_cm,
    up.weight_kg,
    up.fitness_level,
    ARRAY_AGG(ug.goal) FILTER (WHERE ug.goal IS NOT NULL) AS goals,
    up.nutrition,
    up.sleep_hours,
    up.created_at,
    up.updated_at
FROM user_profiles up
LEFT JOIN user_goals ug ON ug.user_id = up.user_id
GROUP BY up.user_id, up.age, up.gender, up.height_cm, up.weight_kg, up.fitness_level,
         up.nutrition, up.sleep_hours, up.created_at, up.updated_at;

-- ===================== Функции =====================
CREATE OR REPLACE FUNCTION create_invite_code(
    p_role VARCHAR(50),
    p_specialty VARCHAR(100),
    p_max_uses INT,
    p_valid_days INT
) RETURNS VARCHAR AS $$
DECLARE
    v_code TEXT;
BEGIN
    v_code := UPPER(p_role) || '-' || TO_CHAR(NOW(), 'YYYY') || '-' ||
              UPPER(REPLACE(
                  REPLACE(
                      COALESCE(p_specialty, 'GENERAL'),
                      ' ', '-'
                  ),
                  '_', '-'
              )) || '-' ||
              LPAD((SELECT COALESCE(MAX(
                  NULLIF(SUBSTRING(code FROM '-[^-]*$'), '')::int, 0)
              ) + 1 FROM invite_codes WHERE code LIKE UPPER(p_role) || '-%'), 3, '0');

    INSERT INTO invite_codes (code, role, specialty, max_uses, is_active, expires_at)
    VALUES (
        v_code,
        p_role,
        p_specialty,
        p_max_uses,
        TRUE,
        CASE WHEN p_valid_days > 0 THEN NOW() + (p_valid_days || ' days')::INTERVAL ELSE NULL END
    );

    RETURN v_code;
END;
$$ LANGUAGE plpgsql;

CREATE OR REPLACE FUNCTION use_invite_code(
    p_code VARCHAR(100)
) RETURNS TABLE(
    is_valid BOOLEAN,
    role VARCHAR(50),
    specialty VARCHAR(100),
    error_msg TEXT
) AS $$
DECLARE
    v_record RECORD;
    v_used_count INT;
BEGIN
    SELECT code, role, specialty, max_uses, is_active, expires_at INTO v_record FROM invite_codes WHERE code = p_code AND is_active;

    IF NOT FOUND THEN
        is_valid := FALSE; role := NULL; specialty := NULL; error_msg := 'Invite code not found or inactive';
        RETURN NEXT;
    END IF;

    IF v_record.expires_at IS NOT NULL AND v_record.expires_at < NOW() THEN
        is_valid := FALSE; role := NULL; specialty := NULL; error_msg := 'Invite code has expired';
        RETURN NEXT;
    END IF;

    SELECT COUNT(*) INTO v_used_count FROM invite_code_uses WHERE invite_code_id = v_record.id;
    IF v_used_count >= v_record.max_uses THEN
        is_valid := FALSE; role := NULL; specialty := NULL; error_msg := 'Invite code has reached its usage limit';
        RETURN NEXT;
    END IF;

    is_valid := TRUE;
    role := v_record.role;
    specialty := v_record.specialty;
    error_msg := NULL;
    RETURN NEXT;
END;
$$ LANGUAGE plpgsql;

CREATE OR REPLACE FUNCTION log_invite_code_use(
    p_code VARCHAR(100),
    p_user_id UUID
) RETURNS VOID AS $$
DECLARE
    v_invite_id UUID;
BEGIN
    SELECT id INTO v_invite_id FROM invite_codes WHERE code = p_code;
    IF v_invite_id IS NULL THEN
        RAISE EXCEPTION 'Invite code not found: %', p_code;
    END IF;

    INSERT INTO invite_code_uses (invite_code_id, user_id) VALUES (v_invite_id, p_user_id);
END;
$$ LANGUAGE plpgsql;

-- Друзья (социальный граф)
CREATE TABLE IF NOT EXISTS friends (
    id              SERIAL PRIMARY KEY,
    user_id         UUID NOT NULL REFERENCES users(id) ON DELETE CASCADE,
    friend_name     TEXT NOT NULL,
    friend_user_id  UUID REFERENCES users(id) ON DELETE SET NULL,
    status          TEXT NOT NULL DEFAULT 'offline',
    added_at        TIMESTAMP NOT NULL DEFAULT CURRENT_TIMESTAMP
);

CREATE INDEX IF NOT EXISTS idx_friends_user ON friends(user_id);
CREATE INDEX IF NOT EXISTS idx_friends_pair ON friends(user_id, friend_name);

CREATE TABLE IF NOT EXISTS dishes (
    id            SERIAL PRIMARY KEY,
    owner_user_id UUID REFERENCES users(id) ON DELETE CASCADE,
    name          TEXT NOT NULL,
    meal_slot     TEXT NOT NULL DEFAULT 'any',
    kcal          INTEGER NOT NULL DEFAULT 0,
    protein_g     INTEGER NOT NULL DEFAULT 0,
    fat_g         INTEGER NOT NULL DEFAULT 0,
    carbs_g       INTEGER NOT NULL DEFAULT 0,
    created_at    TIMESTAMP NOT NULL DEFAULT CURRENT_TIMESTAMP
);

CREATE INDEX IF NOT EXISTS idx_dishes_owner ON dishes(owner_user_id);
CREATE INDEX IF NOT EXISTS idx_dishes_name ON dishes(name);

INSERT INTO dishes (owner_user_id, name, meal_slot, kcal, protein_g, fat_g, carbs_g)
SELECT NULL, v.name, v.meal_slot, v.kcal, v.protein_g, v.fat_g, v.carbs_g
FROM (VALUES
    ('Овсянка с ягодами', 'breakfast', 360, 12, 10, 54),
    ('Омлет со шпинатом', 'breakfast', 390, 27, 21, 18),
    ('Курица с гречкой', 'lunch', 480, 38, 14, 48),
    ('Индейка с киноа', 'lunch', 510, 42, 15, 47),
    ('Боул с лососем', 'dinner', 540, 34, 22, 48),
    ('Треска с овощами', 'dinner', 390, 38, 12, 27),
    ('Йогурт и ягоды', 'snack', 210, 18, 5, 24),
    ('Протеиновый смузи', 'snack', 240, 24, 5, 25)
) AS v(name, meal_slot, kcal, protein_g, fat_g, carbs_g)
WHERE NOT EXISTS (SELECT 1 FROM dishes WHERE owner_user_id IS NULL);

CREATE TABLE IF NOT EXISTS nutrition_meals (
    id         SERIAL PRIMARY KEY,
    user_id    UUID NOT NULL REFERENCES users(id) ON DELETE CASCADE,
    name       TEXT NOT NULL,
    calories   INTEGER NOT NULL DEFAULT 0,
    meal_time  TEXT NOT NULL DEFAULT '',
    grams      INTEGER NOT NULL DEFAULT 0,
    meal_slot  TEXT NOT NULL DEFAULT '',
    eaten      BOOLEAN NOT NULL DEFAULT FALSE,
    dish_id    INTEGER REFERENCES dishes(id) ON DELETE SET NULL,
    created_at TIMESTAMP NOT NULL DEFAULT CURRENT_TIMESTAMP
);

CREATE INDEX IF NOT EXISTS idx_nutrition_meals_user
    ON nutrition_meals(user_id, created_at DESC);

-- Социальные функции: таблица лидеров и заявки в друзья
CREATE TABLE IF NOT EXISTS leaderboard (
    user_id      UUID PRIMARY KEY REFERENCES users(id) ON DELETE CASCADE,
    display_name TEXT NOT NULL DEFAULT '',
    points       INTEGER NOT NULL DEFAULT 0,
    xp           INTEGER NOT NULL DEFAULT 0,
    workouts     INTEGER NOT NULL DEFAULT 0,
    updated_at   TIMESTAMP NOT NULL DEFAULT CURRENT_TIMESTAMP
);

CREATE INDEX IF NOT EXISTS idx_leaderboard_points ON leaderboard(points DESC, xp DESC);

-- Ожидающие/принятые заявки в друзья между пользователями.
CREATE TABLE IF NOT EXISTS friend_requests (
    id           SERIAL PRIMARY KEY,
    from_user_id UUID NOT NULL REFERENCES users(id) ON DELETE CASCADE,
    to_user_id   UUID NOT NULL REFERENCES users(id) ON DELETE CASCADE,
    status       TEXT NOT NULL DEFAULT 'pending'
                 CHECK (status IN ('pending', 'accepted', 'declined')),
    created_at   TIMESTAMP NOT NULL DEFAULT CURRENT_TIMESTAMP,
    UNIQUE (from_user_id, to_user_id)
);

CREATE INDEX IF NOT EXISTS idx_friend_requests_to
    ON friend_requests(to_user_id, status);

-- Жалобы пользователей (напр. на некорректное фото). Отправляются в oncall-bot.
CREATE TABLE IF NOT EXISTS reports (
    id              SERIAL PRIMARY KEY,
    reporter_id     UUID NOT NULL REFERENCES users(id) ON DELETE CASCADE,
    reported_user_id UUID NOT NULL REFERENCES users(id) ON DELETE CASCADE,
    reason          TEXT NOT NULL DEFAULT '',
    created_at      TIMESTAMP NOT NULL DEFAULT CURRENT_TIMESTAMP
);

CREATE INDEX IF NOT EXISTS idx_reports_reported ON reports(reported_user_id, created_at DESC);

-- ===================== Персональные дельты классификатора =====================
CREATE TABLE IF NOT EXISTS classifier_deltas (
    user_id    UUID PRIMARY KEY REFERENCES users(id) ON DELETE CASCADE,
    delta      JSONB NOT NULL,
    updated_at TIMESTAMPTZ NOT NULL DEFAULT NOW()
);

-- ===================== Приёмы пищи и трекер воды =====================
CREATE TABLE IF NOT EXISTS meal_slots (
    id          UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    user_id     UUID NOT NULL REFERENCES users(id) ON DELETE CASCADE,
    slot_name   VARCHAR(50) NOT NULL,
    slot_time   TIME,
    is_active   BOOLEAN NOT NULL DEFAULT true,
    sort_order  INT NOT NULL DEFAULT 0,
    created_at  TIMESTAMPTZ NOT NULL DEFAULT NOW()
);

CREATE INDEX IF NOT EXISTS idx_meal_slots_user ON meal_slots(user_id);
CREATE INDEX IF NOT EXISTS idx_meal_slots_user_active ON meal_slots(user_id, is_active);

CREATE TABLE IF NOT EXISTS meal_entries (
    id            UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    user_id       UUID NOT NULL REFERENCES users(id) ON DELETE CASCADE,
    meal_slot_id  UUID NOT NULL REFERENCES meal_slots(id) ON DELETE CASCADE,
    dish_id       INT NOT NULL REFERENCES dishes(id) ON DELETE CASCADE,
    date          DATE NOT NULL,
    portion_grams INT NOT NULL CHECK (portion_grams > 0),
    eaten_at      TIME,
    created_at    TIMESTAMPTZ NOT NULL DEFAULT NOW()
);

CREATE INDEX IF NOT EXISTS idx_meal_entries_user_date ON meal_entries(user_id, date);
CREATE INDEX IF NOT EXISTS idx_meal_entries_slot ON meal_entries(meal_slot_id);

CREATE TABLE IF NOT EXISTS water_intake (
    id         UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    user_id    UUID NOT NULL REFERENCES users(id) ON DELETE CASCADE,
    glasses    INT NOT NULL DEFAULT 1 CHECK (glasses >= 0),
    date       DATE NOT NULL,
    created_at TIMESTAMPTZ NOT NULL DEFAULT NOW()
);

CREATE INDEX IF NOT EXISTS idx_water_intake_user_date ON water_intake(user_id, date);
CREATE UNIQUE INDEX IF NOT EXISTS uq_water_intake_user_date ON water_intake(user_id, date);

CREATE TABLE IF NOT EXISTS daily_water_goal (
    user_id         UUID PRIMARY KEY REFERENCES users(id) ON DELETE CASCADE,
    glasses_per_day INT NOT NULL DEFAULT 8 CHECK (glasses_per_day >= 0),
    updated_at      TIMESTAMPTZ NOT NULL DEFAULT NOW()
);

-- Дополнить существующий каталог блюд полями воды и иконки (таблица уже существует с SERIAL id)
ALTER TABLE dishes ADD COLUMN IF NOT EXISTS water_content_g INT NOT NULL DEFAULT 0;
ALTER TABLE dishes ADD COLUMN IF NOT EXISTS icon_url VARCHAR(500);
