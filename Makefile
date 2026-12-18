.PHONY: build test demo grafico serve assets check clean
build:
	go build -o bin/.ara1884-bin .
test:
	go vet ./...
	go test ./... -count=1
demo:
	./bin/ara1884 demo
grafico:
	./bin/ara1884 grafico assets/grafico.svg
serve:
	./bin/ara1884 serve
assets:
	python3 tools/make_assets.py
check: test
	./bin/ara1884 grafico /tmp/ara1884-grafico-check.svg
	diff assets/grafico.svg /tmp/ara1884-grafico-check.svg
	./bin/ara1884 demo > /dev/null
	./bin/ara1884 journal exemplo/entries.json > /dev/null
clean:
	rm -f bin/.ara1884-bin
