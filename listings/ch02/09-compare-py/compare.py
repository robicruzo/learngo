import csv
from collections import defaultdict

totals = defaultdict(lambda: [0, 0.0])
with open("coffee.csv", newline="") as f:
    for row in csv.DictReader(f):
        try:
            qty, price = int(row["qty"]), float(row["unit_price"])
        except (TypeError, ValueError):
            continue  # Python: exceptions decide what is "bad"
        if qty <= 0:
            continue
        totals[row["store"]][0] += 1
        totals[row["store"]][1] += qty * price

for store, (n, rev) in sorted(totals.items(), key=lambda kv: (-kv[1][1], kv[0])):
    print(f"{store:>8} {n:5d} {rev:8.2f}")
