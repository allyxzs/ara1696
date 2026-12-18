.PHONY: build test demo grafico serve assets check clean
build:
	go build -o bin/.ara1696-bin .
test:
	go vet ./...
	go test ./... -count=1
demo:
	./bin/ara1696 demo
grafico:
	./bin/ara1696 grafico assets/grafico.svg
serve:
	./bin/ara1696 serve
assets:
	python3 tools/make_assets.py
check: test
	./bin/ara1696 grafico assets/.grafico-check.svg
	diff assets/grafico.svg assets/.grafico-check.svg
	rm -f assets/.grafico-check.svg
	./bin/ara1696 demo > /dev/null
	./bin/ara1696 review exemplo/entries.json > /dev/null
clean:
	rm -f bin/.ara1696-bin
