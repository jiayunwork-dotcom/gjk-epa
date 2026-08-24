# gjk-epa：凸多边形间隙核算命令行工具（GJK 分离距离 / EPA 穿透深度）

对输入的两个凸多边形，用 GJK 判定分离或穿透并给出最近距离或穿透深度，
供装配间隙校核使用。

## 构建 / 运行 / 测试

```text
go build ./...
go run . query example/clearance-rect.json
go test ./...
```

运行示例（分离间隙 2、接触法向 +x）：

```
case: clearance-rect
contact: separated
distance: 2.000000
normal: 1.000000 0.000000
```

## 评测镜像

本目录评测专用文件（勿覆盖项目自带 Dockerfile/README）：

- `benzhi.Dockerfile`
- `build_benzhi_docker.sh`
- `BENZHI_README.md`（本文件）

两种架构都要构建并进容器验证：

```bash
chmod +x build_benzhi_docker.sh
./build_benzhi_docker.sh <image-name> linux/arm64
./build_benzhi_docker.sh <image-name> linux/amd64
docker run -it <image-name>:latest
```
