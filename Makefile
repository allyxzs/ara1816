.PHONY: build test demo grafico serve assets check clean
build:
	go build -o bin/.ara1816-bin .
test:
	go vet ./...
	go test ./... -count=1
demo:
	./bin/ara1816 demo
grafico:
	./bin/ara1816 grafico assets/grafico.svg
serve:
	./bin/ara1816 serve
assets:
	python3 tools/make_assets.py
check: test
	./bin/ara1816 grafico /tmp/ara1816-grafico-check.svg
	diff assets/grafico.svg /tmp/ara1816-grafico-check.svg
	./bin/ara1816 demo > /dev/null
	./bin/ara1816 convert exemplo/fusos.json > /dev/null
clean:
	rm -f bin/.ara1816-bin
