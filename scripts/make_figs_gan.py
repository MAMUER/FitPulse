"""Построение реальных рисунков 2.12 и 2.13 по данным репозитория.

- Эталон: datasets/processed/training_plans.csv (19 параметров плана + класс + 5 признаков).
- Адаптивная генерация: models/gan_generator.pt (условная ГАН).
- Статические шаблоны: средний план по классу (фиксированный шаблон без персонализации).

Запуск (из корня репозитория):
    python scripts/make_figs_gan.py
"""

import json
import sys
from pathlib import Path

import matplotlib

matplotlib.use("Agg")
import matplotlib.pyplot as plt  # noqa: E402
import numpy as np  # noqa: E402
import torch  # noqa: E402

sys.path.insert(0, str(Path("cmd/ml_generator").resolve()))
from gan_model import PLAN_DIM, ConditionalGAN, build_condition  # noqa: E402

DATA = "datasets/processed/training_plans.csv"
MODEL = "models/gan_generator.pt"
OUT_DIR = Path("docs/diagrams")


def main():
    data = np.loadtxt(DATA, delimiter=",", skiprows=1)
    plans = data[:, :PLAN_DIM].astype(np.float32)
    classes = data[:, PLAN_DIM].astype(int)
    feats = data[:, PLAN_DIM + 1 : PLAN_DIM + 6].astype(np.float32)

    plan_min = plans.min(axis=0)
    plan_max = plans.max(axis=0)
    scale = np.where(plan_max - plan_min == 0, 1.0, plan_max - plan_min)

    # Статический шаблон: средний план по классу
    static_tpl = {int(c): plans[classes == c].mean(axis=0) for c in np.unique(classes)}
    static_pred = np.stack([static_tpl[int(c)] for c in classes])

    # Адаптивная генерация: по одному плану на строку через ГАН
    device = "cuda" if torch.cuda.is_available() else "cpu"
    gan = ConditionalGAN(device=device)
    gan.load(Path(MODEL))
    with open("models/gan_norm_params.json") as f:
        nparams = json.load(f)
    nmin = np.array(nparams["plan_min"], dtype=np.float32)
    nmax = np.array(nparams["plan_max"], dtype=np.float32)
    adaptive_norm = np.zeros_like(plans)
    for i in range(len(plans)):
        cond = build_condition(int(classes[i]), feats[i])
        adaptive_norm[i] = gan.generate(
            torch.tensor(cond, dtype=torch.float32), num_samples=1
        )[0]
    # Денормализация из [-1, 1] в сырой диапазон (без клипа к [0,1])
    adaptive_pred = (adaptive_norm + 1.0) / 2.0 * (nmax - nmin) + nmin

    def norm_err(pred):
        return np.abs(pred - plans) / scale  # (N, PLAN_DIM)

    err_static = norm_err(static_pred).mean(axis=1)
    err_adaptive = norm_err(adaptive_pred).mean(axis=1)

    # Точность = доля строк со средней нормированной ошибкой < 0.2
    TOL = 0.2
    acc_static = (err_static < TOL).astype(float)
    acc_adaptive = (err_adaptive < TOL).astype(float)

    # ---- Рис. 2.12: точность по классам ----
    cls_names = sorted(static_tpl.keys())
    overall_static = acc_static.mean()
    overall_adaptive = acc_adaptive.mean()
    per_class_static = [acc_static[classes == c].mean() for c in cls_names]
    per_class_adaptive = [acc_adaptive[classes == c].mean() for c in cls_names]

    x = np.arange(len(cls_names))
    fig, ax = plt.subplots(figsize=(9, 4.5))
    ax.bar(x - 0.2, per_class_static, 0.4, label="Статические шаблоны")
    ax.bar(x + 0.2, per_class_adaptive, 0.4, label="Адаптивная генерация (ГАН)")
    ax.set_xticks(x)
    ax.set_xticklabels([str(c) for c in cls_names])
    ax.set_xlabel("Класс функционального состояния")
    ax.set_ylabel("Accuracy (доля планов с ошибкой < 0.2)")
    ax.set_ylim(0, 1)
    ax.legend()
    ax.grid(True, axis="y", alpha=0.3)
    fig.tight_layout()
    fig.savefig(OUT_DIR / "fig2_12_accuracy_comparison.png", dpi=150)
    plt.close(fig)

    # ---- Рис. 2.13: распределение ошибок (адаптивная) ----
    fig, ax = plt.subplots(figsize=(8, 4.5))
    ax.hist(err_adaptive, bins=30, color="#4C78A8", edgecolor="white")
    ax.set_xlabel("Нормированная абсолютная ошибка плана (MAE)")
    ax.set_ylabel("Частота")
    ax.grid(True, axis="y", alpha=0.3)
    fig.tight_layout()
    fig.savefig(OUT_DIR / "fig2_13_error_distribution.png", dpi=150)
    plt.close(fig)

    metrics = {
        "n": int(len(plans)),
        "overall_static_accuracy": round(float(overall_static), 4),
        "overall_adaptive_accuracy": round(float(overall_adaptive), 4),
        "per_class_static": [round(float(v), 4) for v in per_class_static],
        "per_class_adaptive": [round(float(v), 4) for v in per_class_adaptive],
        "adaptive_mae_mean": round(float(err_adaptive.mean()), 4),
        "static_mae_mean": round(float(err_static.mean()), 4),
    }
    print(json.dumps(metrics, ensure_ascii=False, indent=2))


if __name__ == "__main__":
    main()
