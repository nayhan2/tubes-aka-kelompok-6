"""Grafik laporan. Pakai: pip install matplotlib  lalu  python plot.py"""
import csv
import matplotlib.pyplot as plt
import numpy as np

with open("benchmark_results.csv") as f:
    rows = list(csv.DictReader(f))
with open("hour_distribution.csv") as f:
    hours = list(csv.DictReader(f))

synthetic = hours[0]["source"] != "Kaggle"
mark = " [DATA SINTETIS - JANGAN DIPAKAI]" if synthetic else ""
names = {"acak": "Data asli (diacak)", "naik": "Terurut naik", "turun": "Terurut turun"}
scenarios = [s for s in names if any(r["scenario"] == s for r in rows)]

fig, axes = plt.subplots(1, len(scenarios), figsize=(5 * len(scenarios), 4.2), sharey=True, squeeze=False)
for ax, sc in zip(axes[0], scenarios):
    data = sorted((r for r in rows if r["scenario"] == sc), key=lambda r: int(r["n"]))
    for key, label, style in (("iter_ns", "Iteratif", "o-"), ("rec_ns", "Rekursif", "s--")):
        pts = [(int(r["n"]), float(r[key]) / 1000) for r in data if r[key]]
        if not pts:
            continue
        x, y = map(np.array, zip(*pts))
        ax.plot(x, y, style, label=label)
        if len(x) > 2:  # regresi linear T = a*n + b
            a, b = np.polyfit(x, y, 1)
            r2 = 1 - np.sum((y - (a * x + b)) ** 2) / np.sum((y - y.mean()) ** 2)
            big = x >= 100
            slope = np.polyfit(np.log(x[big]), np.log(y[big]), 1)[0] if big.sum() > 1 else float("nan")
            print(f"{sc:6} {label:9} a={a*1000:.3f} ns/elemen  b={b:.3f} us  R2={r2:.4f}  slope log-log={slope:.2f}")
    ax.set_title(names[sc])
    ax.set_xlabel("Ukuran input n (sesi)")
    ax.grid(alpha=0.3)
    ax.legend()
axes[0][0].set_ylabel("Running time (mikrodetik)")
fig.suptitle("Counting Sort Iteratif vs Rekursif" + mark)
fig.tight_layout()
fig.savefig("grafik_running_time.png", dpi=200)

plt.figure(figsize=(10, 4.5))
h = [int(r["hour"]) for r in hours]
bars = plt.bar(h, [int(r["sessions"]) for r in hours])
plt.bar_label(bars, fontsize=7)
plt.xticks(h)
plt.xlabel("Jam mulai pengisian (0-23)")
plt.ylabel("Jumlah sesi")
plt.title("Distribusi Sesi Pengisian EV per Jam" + mark)
plt.tight_layout()
plt.savefig("grafik_jam_sibuk.png", dpi=200)
print("Tersimpan: grafik_running_time.png, grafik_jam_sibuk.png")
