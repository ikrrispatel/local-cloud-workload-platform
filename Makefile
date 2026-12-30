.PHONY: test measure
test:
	go mod verify
	go vet ./...
	go test -count=1 ./...
measure:
	KS_MEASURE=1 go test -count=1 -run TestCorpus .
	cp reports/placement.csv reports/repeat.csv
	scripts/measure.sh
	python3 scripts/summary.py
