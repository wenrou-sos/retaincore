FROM golang:1.24.0
ENV GOTOOLCHAIN=local CGO_ENABLED=1
WORKDIR /workspace
COPY . .
RUN apt-get update && apt-get install -y --no-install-recommends nodejs npm && rm -rf /var/lib/apt/lists/*
RUN go mod download && npm install --prefix frontend && npm run build --prefix frontend && go build ./...
CMD ["bash"]
