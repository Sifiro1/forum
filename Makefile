.PHONY: build run docker-build docker-run clean

build:
	go build -o server .

run: build
	./server

docker-build:
	docker image build -t forum:latest .

docker-run: docker-build
	docker container run -d -p 8080:8080 --name forum forum:latest

clean:
	rm -f server forum.db
	docker container rm -f forum 2>/dev/null || true
	docker image rmi forum:latest 2>/dev/null || true
