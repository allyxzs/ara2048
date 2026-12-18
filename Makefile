.PHONY: build test demo grafico serve assets check clean
build:
	go build -o bin/.ara2048-bin .
test:
	go vet ./...
	go test ./... -count=1
demo:
	./bin/ara2048 demo
grafico:
	./bin/ara2048 grafico assets/grafico.svg
serve:
	./bin/ara2048 serve
assets:
	python3 tools/make_assets.py
check: test
	./bin/ara2048 grafico /tmp/ara2048-grafico-check.svg
	diff assets/grafico.svg /tmp/ara2048-grafico-check.svg
	./bin/ara2048 demo > /dev/null
	./bin/ara2048 evaluate exemplo/items.json > /dev/null
clean:
	rm -f bin/.ara2048-bin
