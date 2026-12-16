.PHONY: build test demo grafico serve assets check clean

build:
	go build -o bin/.ara956-bin .

test:
	go vet ./...
	go test ./... -count=1

demo:
	./bin/ara956 demo

grafico:
	./bin/ara956 grafico assets/grafico.svg

serve:
	./bin/ara956 serve

assets:
	python3 tools/make_assets.py

check: test
	./bin/ara956 grafico /tmp/ara956-grafico-check.svg
	diff assets/grafico.svg /tmp/ara956-grafico-check.svg
	./bin/ara956 demo > /dev/null
	./bin/ara956 planejar exemplo/tarefa.json > /dev/null

clean:
	rm -f bin/.ara956-bin
