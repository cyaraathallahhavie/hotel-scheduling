import os
import numpy as np
import pandas as pd
import matplotlib.pyplot as plt

BASE_DIR = os.path.dirname(os.path.abspath(__file__))
CSV_PATH = os.path.join(BASE_DIR, "runtime.csv")
OUT_DIR = BASE_DIR
os.makedirs(OUT_DIR, exist_ok=True)

df = pd.read_csv(CSV_PATH)
required = {"n", "skenario", "versi", "waktu_ms", "jumlah_terpilih"}
if not required.issubset(df.columns):
    raise ValueError("Kolom runtime.csv tidak lengkap.")

# Grafik 1: running time terhadap ukuran input, dipisahkan per skenario.
fig, axes = plt.subplots(1, 3, figsize=(16, 4.8), sharey=False)
scenario_order = ["acak", "terbaik", "terburuk"]
version_order = ["iteratif", "rekursif"]
for ax, scenario in zip(axes, scenario_order):
    part = df[df["skenario"] == scenario]
    for version in version_order:
        subset = part[part["versi"] == version].sort_values("n")
        ax.plot(subset["n"], subset["waktu_ms"], marker="o", label=version.capitalize())
    ax.set_title("Skenario " + scenario.capitalize())
    ax.set_xlabel("Ukuran input (n)")
    ax.set_ylabel("Running time (ms)")
    ax.grid(True, alpha=0.3)
    ax.legend()
fig.suptitle("Perbandingan Running Time Iteratif dan Rekursif")
fig.tight_layout()
fig.savefig(os.path.join(OUT_DIR, "grafik_runtime.png"), dpi=200, bbox_inches="tight")
plt.close(fig)

# Grafik 2: perbandingan tiga skenario untuk masing-masing versi.
fig, axes = plt.subplots(1, 2, figsize=(13, 4.8), sharey=False)
for ax, version in zip(axes, version_order):
    part = df[df["versi"] == version]
    for scenario in scenario_order:
        subset = part[part["skenario"] == scenario].sort_values("n")
        ax.plot(subset["n"], subset["waktu_ms"], marker="o", label=scenario.capitalize())
    ax.set_title("Versi " + version.capitalize())
    ax.set_xlabel("Ukuran input (n)")
    ax.set_ylabel("Running time (ms)")
    ax.grid(True, alpha=0.3)
    ax.legend()
fig.suptitle("Perbandingan Running Time Antar Skenario")
fig.tight_layout()
fig.savefig(os.path.join(OUT_DIR, "grafik_skenario.png"), dpi=200, bbox_inches="tight")
plt.close(fig)

# Grafik 3: normalisasi T(n)/(n log2 n). n=1 dikeluarkan karena log2(1)=0.
valid = df[df["n"] > 1].copy()
valid["rasio_nlogn"] = valid["waktu_ms"] / (
    valid["n"] * np.log2(valid["n"])
)
fig, axes = plt.subplots(1, 3, figsize=(16, 4.8), sharey=False)
for ax, scenario in zip(axes, scenario_order):
    part = valid[valid["skenario"] == scenario]
    for version in version_order:
        subset = part[part["versi"] == version].sort_values("n")
        ax.plot(subset["n"], subset["rasio_nlogn"], marker="o", label=version.capitalize())
    ax.set_title("Skenario " + scenario.capitalize())
    ax.set_xlabel("Ukuran input (n)")
    ax.set_ylabel("T(n) / (n log₂ n)")
    ax.grid(True, alpha=0.3)
    ax.legend()
fig.suptitle("Validasi Empiris Pertumbuhan terhadap n log₂ n (n > 1)")
fig.tight_layout()
fig.savefig(os.path.join(OUT_DIR, "grafik_validasi_nlogn.png"), dpi=200, bbox_inches="tight")
plt.close(fig)

print("Tiga grafik berhasil dibuat di folder hasil/.")
