# gjk-epa：Go 凸多边形间隙核算服务，入口 go run . serve 与 POST /api/query

给定两个凸多边形（装配零件轮廓），在闵可夫斯基差 A⊖B 上跑 GJK 判断分离或穿透，算出最近距离与接触法向；若原点在差集内部则改走 EPA，算出最小穿透深度与推开方向。顶点不足、非凸、面积为零必须拒绝。分离时距离≥0 且支撑点在差集边界；只把一体沿分离法向平移 d，报告距离应增加约 d；两体整体平移间隙不变；已知重叠矩形的 EPA 深度应对上较小重叠量，沿推开方向平移后不得仍穿透。

## 构建

```
go run . serve -addr :8080
go run . query example/clearance-rect.json
go build ./...
go test ./...
```

## API

- `POST /api/query` — 两凸体 → 分离距离或穿透深度、接触法向
- `POST /api/rules` — 平移加减间隙与已知重叠深度交叉核对
- `GET /api/health` — 存活

Module targets Go 1.21.
