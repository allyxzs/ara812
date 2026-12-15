.PHONY: build test demo grafico serve assets check clean

build:
	go build -o bin/.ara812-bin .

test:
	go vet ./...
	go test ./... -count=1

demo:
	./bin/ara812 demo

grafico:
	./bin/ara812 grafico assets/grafico.svg

serve:
	./bin/ara812 serve

assets:
	python3 tools/make_assets.py

check: test
	./bin/ara812 grafico /tmp/ara812-grafico-check.svg
	diff assets/grafico.svg /tmp/ara812-grafico-check.svg
	./bin/ara812 demo > /dev/null
	./bin/ara812 masmorra --semente 812 > /dev/null
	./bin/ara812 balancear --ficha exemplo/ficha-exemplo.json > /dev/null

clean:
	rm -f bin/.ara812-bin
