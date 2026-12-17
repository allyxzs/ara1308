.PHONY: build test demo grafico serve assets check clean
build:
	go build -o bin/.ara1308-bin .
test:
	go vet ./...
	go test ./... -count=1
demo:
	./bin/ara1308 demo
grafico:
	./bin/ara1308 grafico assets/grafico.svg
serve:
	./bin/ara1308 serve
assets:
	python3 tools/make_assets.py
check: test
	./bin/ara1308 grafico /tmp/ara1308-grafico-check.svg
	diff assets/grafico.svg /tmp/ara1308-grafico-check.svg
	./bin/ara1308 demo > /dev/null
	./bin/ara1308 explore exemplo/pecas.json > /dev/null
clean:
	rm -f bin/.ara1308-bin
