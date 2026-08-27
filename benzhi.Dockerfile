FROM golang:1.24.0

ENV GOTOOLCHAIN=local
WORKDIR /workspace
RUN apt-get update \
    && apt-get install -y --no-install-recommends nodejs npm \
    && rm -rf /var/lib/apt/lists/*
COPY go.mod go.sum ./
RUN go mod download
COPY . .
RUN cd frontend && npm install && npm run build
RUN go build ./...
CMD ["bash"]
