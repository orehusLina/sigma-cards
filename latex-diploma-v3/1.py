import numpy as np
import matplotlib.pyplot as plt

# Ось времени (дни)
t_max = 40
t = np.linspace(0, t_max, 1200)

# Кривая 1: без повторений (быстрое забывание)
S0 = 5.0
r_no_review = np.exp(-t / S0)

# Кривая 2: с повторениями по расписанию (FSRS-стиль, иллюстративно)
review_days = [1, 3, 7, 14, 30]  # моменты повторений (вертикальные пунктиры)
stabilities = [2.5, 5, 9, 16, 28, 45]  # после каждого повторения забывание медленнее

x2, y2 = [], []
for i in range(len(review_days) + 1):
    start = 0 if i == 0 else review_days[i - 1]
    end = review_days[i] if i < len(review_days) else t_max

    tt = np.linspace(start, end, 140)
    rr = np.exp(-(tt - start) / stabilities[i])

    x2.extend(tt.tolist())
    y2.extend(rr.tolist())

    # "подпрыгивание" после повторения
    if i < len(review_days):
        x2.extend([review_days[i], review_days[i]])
        y2.extend([rr[-1], 0.98])

plt.figure(figsize=(11, 6))
plt.plot(t, r_no_review, color="#D94E4E", lw=2.5, label="Без повторений")
plt.plot(x2, y2, color="#2E6FDD", lw=2.5, label="Оптимальное расписание (FSRS v6)")

for d in review_days:
    plt.axvline(d, color="gray", linestyle="--", lw=1)

plt.ylim(0, 1.05)
plt.xlim(0, t_max)
plt.xlabel("Время, дни")
plt.ylabel("Вероятность воспроизведения (R)")
plt.title("Кривая забывания и эффект распределённой практики")
plt.grid(alpha=0.25)
plt.legend(loc="upper right")
plt.tight_layout()
plt.savefig("D:/code/SigmaCards/latex-diploma/pics/forgetting_curve_fsrs.png", dpi=300)
plt.show()
