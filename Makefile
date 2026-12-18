.PHONY: build test demo grafico serve assets check clean
build:
	go build -o bin/.ara1644-bin .
test:
	go vet ./...
	go test ./... -count=1
demo:
	./bin/ara1644 demo
grafico:
	./bin/ara1644 grafico assets/grafico.svg
serve:
	./bin/ara1644 serve
assets:
	python3 tools/make_assets.py
check: test
	./bin/ara1644 grafico /tmp/ara1644-grafico-check.svg
	diff assets/grafico.svg /tmp/ara1644-grafico-check.svg
	./bin/ara1644 demo > /dev/null
	./bin/ara1644 coach exemplo/exemplo.json > /dev/null
clean:
	rm -f bin/.ara1644-bin
