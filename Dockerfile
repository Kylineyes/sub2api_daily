# 看板服务运行镜像：直接使用发布包中已编译好的 linux 二进制，无需在容器内编译。
FROM alpine:3.20
RUN apk add --no-cache ca-certificates tzdata
ENV TZ=Asia/Shanghai
WORKDIR /app
COPY bin/dashboard /app/bin/dashboard
COPY dashboard /app/dashboard
COPY config.example.yaml /app/config.example.yaml
EXPOSE 8088
ENTRYPOINT ["/app/bin/dashboard"]
CMD ["--config","/app/config.yaml","--dir","/app/dashboard","--addr","0.0.0.0:8088"]
