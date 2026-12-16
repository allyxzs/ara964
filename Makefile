.PHONY: build test demo grafico serve assets check clean

build:
	go build -o bin/.ara964-bin .

test:
	go vet ./...
	go test ./... -count=1

demo:
	./bin/ara964 demo

grafico:
	./bin/ara964 grafico assets/grafico.svg

serve:
	./bin/ara964 serve

assets:
	python3 tools/make_assets.py

check: test
	./bin/ara964 grafico /tmp/ara964-grafico-check.svg
	diff assets/grafico.svg /tmp/ara964-grafico-check.svg
	./bin/ara964 demo > /dev/null
	./bin/ara964 avaliar exemplo/sessao.json > /dev/null

clean:
	rm -f bin/.ara964-bin
