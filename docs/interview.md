# Five practical defenses

1. **Durable intent and recovery.** Run go test -run 'TestLate|TestLostStart|TestTimeout' -v. Identify the exact crash window between creating a named container and saving its ID. Why does a database transaction alone leave a gap?
2. **Two-dimensional placement.** Run make measure in a scratch checkout. Recompute admitted totals on burst and mixed. Hand-score a CPU-heavy request with the skew weight zero and two. When can saving a lopsided space help the next job?
3. **Generations and reservations.** Run go test -race -run 'TestStore|TestConcurrentReservations|TestSpread'. Draw a stale change arriving after deletion and recreation. Which check prevents it? Why charge a stopping instance?
4. **Readiness and rollback.** Run TestFullRollback. Pin all four spread slots and change Args. Explain why surge is impossible. With the reviewed image run go test -count=1 -run TestRealTrial -v. Count dropped requests and retained IDs. Why does the observation cadence matter?
5. **Trust and measurement.** Compare docker.txt with process.txt. Identify daemon privileges, cgroup versus controller counters, the closed-loop probe bias and why a 0 ns median cannot mean free placement. How would an open-loop load generator change the experiment?

Try the CLI twice with the same generation. A conflict is expected. For a safe fault exercise use the integration test's verified immutable ID rather than ad hoc host commands. Test changes only in disposable state.
