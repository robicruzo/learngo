from collections import Counter, defaultdict

counts = Counter("the quick cat and the lazy dog and the bat".split())
print(" ".join(f"{w}={n}" for w, n in sorted(counts.items())), len(counts))

by_len = defaultdict(list)
for w in counts:
    by_len[len(w)].append(w)
for n in sorted(by_len):
    print(n, sorted(by_len[n]))
