.PHONY: build test demo grafico serve assets check clean
build:
	go build -o bin/.ara1052-bin .
test:
	go vet ./...
	go test ./... -count=1
demo:
	./bin/ara1052 demo
grafico:
	./bin/ara1052 grafico assets/grafico.svg
serve:
	./bin/ara1052 serve
assets:
	python3 tools/make_assets.py
check: test
	./bin/ara1052 grafico /tmp/ara1052-grafico-check.svg
	diff assets/grafico.svg /tmp/ara1052-grafico-check.svg
	./bin/ara1052 demo > /dev/null
	./bin/ara1052 atlas exemplo/pontos.json > /dev/null
clean:
	rm -f bin/.ara1052-bin
