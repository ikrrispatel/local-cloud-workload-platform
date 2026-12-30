"""Summarize equal-sized traces. Timed decisions exclude admission and expiry."""
import csv
from statistics import median, mean

def rows(name):
    with open(name) as f:
        return list(csv.DictReader(f))

runs = rows('reports/placement.csv')
repeat = rows('reports/repeat.csv')
assert len(runs) == len(repeat) == 600
for a, b in zip(runs, repeat):
    assert list(a.values())[:12] == list(b.values())[:12]
    assert int(a['violations']) == 0

print("10000 arrivals, means across five seeds, medians for timing")
print("trace policy admit% CPU% memory% skew Jain p50/p95/p99 ns arrivals/s repeat/s")
for trace in ['all'] + sorted({r['kind'] for r in runs}):
    for policy in ['first','round','tight','balance']:
        def sample(data):
            return [r for r in data if r['n']=='10000' and r['policy']==policy and trace in ('all',r['kind'])]
        subset = sample(runs)
        def avg(key):
            return mean(float(r[key]) for r in subset)
        def med(key, data=runs):
            return int(median(int(r[key]) for r in sample(data)))
        print(trace, policy, f"{avg('admitted')/100:.2f} {100*avg('mean_cpu'):.2f} {100*avg('mean_memory'):.2f} {avg('mean_skew'):.4f} {avg('jain_group_rates'):.4f}",
              *(med(k) for k in ('p50_ns','p95_ns','p99_ns','arrivals_sec')), med('arrivals_sec',repeat))
