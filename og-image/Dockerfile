FROM golang:1.27-bookworm

RUN apt-get update \
    && apt-get install -y unzip \
    && cp /usr/share/zoneinfo/Asia/Tokyo /etc/localtime \
    && echo "Asia/Tokyo" > /etc/timezone

WORKDIR /go/src/github.com/Fukkatsuso/blog/og-image

# バージョンとチェックサムを固定してダウンロードし、ttfファイルを取り出す
ARG KINTO_VERSION=v1.0.1
ARG KINTO_SHA256=9a5033b789c90d27c89bdc36b4523aaff4a3f8856f24c0be17b1112cf756376f
RUN wget -q "https://github.com/ookamiinc/kinto/releases/download/${KINTO_VERSION}/KintoSans.zip" \
    && echo "${KINTO_SHA256}  KintoSans.zip" | sha256sum -c - \
    && mkdir -p /usr/share/fonts/ \
    && unzip KintoSans.zip Kinto\ Sans/*.ttf -d /usr/share/fonts \
    && chmod 644 /usr/share/fonts/Kinto\ Sans \
    && rm KintoSans.zip

COPY go.* ./
RUN go mod download

COPY main.go ./
RUN CGO_ENABLED=0 GOOS=linux go build -mod=readonly -x -o /go/bin/og-image

ENTRYPOINT [ "/go/bin/og-image" ]
