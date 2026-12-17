# 在 Kubernetes 中部署阿里云 CLI MCP 服务

本指南把阿里云 CLI 作为 Streamable HTTP MCP 服务运行在 Kubernetes 中。Pod 使用 AK/SK 调用阿里云 API，MCP 客户端使用单独的 Bearer token 访问 MCP endpoint。

## 构建并推送镜像

从仓库根目录运行 `task docker`。任务会把镜像推送到固定的 Harbor 仓库 `msc-prd-ci-harbor.was.ink/digital-infra-ci-prd/infraverse`：

```powershell
task docker
```

`task docker` 使用当前 Git tag 作为镜像 tag。仓库没有可识别的 tag 时，脚本使用 `v0.0.0`。部署清单中的镜像地址和 tag 必须与推送结果一致。确保当前机器已登录该 Harbor 仓库。

## 创建凭据 Secret

创建 namespace：

```sh
kubectl create namespace aliyun-cli
```

创建保存 AK/SK 和 MCP token 的 Secret。将占位值替换为实际凭据：

```sh
kubectl create secret generic aliyun-credentials \
  --namespace aliyun-cli \
  --from-literal=ALIBABA_CLOUD_ACCESS_KEY_ID='<AK ID>' \
  --from-literal=ALIBABA_CLOUD_ACCESS_KEY_SECRET='<AK secret>' \
  --from-literal=MCP_AUTH_TOKEN='<long-random-token>'
```

`ALIBABA_CLOUD_REGION_ID` 是可选的默认地域配置，不是 AK/SK 认证所必需的。需要地域的 API 可在 MCP 工具调用中传入对应地域参数；如果希望为未显式指定地域的调用设置默认值，可额外把 `ALIBABA_CLOUD_REGION_ID` 加入 Secret。

不要把真实凭据写进 Git 管理的 YAML。Kubernetes Secret 默认使用 Base64 编码，不等同于加密。请限制 Secret 的 RBAC 读取权限，并为集群配置 Secret 静态加密。AK 所属 RAM 身份只授予 MCP 工具需要的 API 权限。

## 部署 MCP 服务

按实际推送 tag 修改 `v0.0.0`。保存为 `aliyun-cli-mcp.yaml`：

```yaml
apiVersion: apps/v1
kind: Deployment
metadata:
  name: aliyun-cli-mcp
  namespace: aliyun-cli
spec:
  replicas: 1
  selector:
    matchLabels:
      app: aliyun-cli-mcp
  template:
    metadata:
      labels:
        app: aliyun-cli-mcp
    spec:
      containers:
        - name: mcp
          image: "msc-prd-ci-harbor.was.ink/digital-infra-ci-prd/infraverse:v0.0.0"
          imagePullPolicy: IfNotPresent
          args:
            - utils
            - mcp
            - stream
            - --host
            - 0.0.0.0
            - --port
            - "8080"
            - --auth-token
            - $(MCP_AUTH_TOKEN)
          env:
            - name: HOME
              value: /tmp
          envFrom:
            - secretRef:
                name: aliyun-credentials
          ports:
            - name: mcp
              containerPort: 8080
              protocol: TCP
          readinessProbe:
            tcpSocket:
              port: mcp
            initialDelaySeconds: 3
            periodSeconds: 10
          livenessProbe:
            tcpSocket:
              port: mcp
            initialDelaySeconds: 10
            periodSeconds: 20
          resources:
            requests:
              cpu: 100m
              memory: 128Mi
            limits:
              cpu: "1"
              memory: 512Mi
---
apiVersion: v1
kind: Service
metadata:
  name: aliyun-cli-mcp
  namespace: aliyun-cli
spec:
  type: ClusterIP
  selector:
    app: aliyun-cli-mcp
  ports:
    - name: mcp
      port: 8080
      targetPort: mcp
      protocol: TCP
```

应用并等待 rollout 完成：

```sh
kubectl apply -f aliyun-cli-mcp.yaml
kubectl -n aliyun-cli rollout status deployment/aliyun-cli-mcp
kubectl -n aliyun-cli logs deployment/aliyun-cli-mcp
```

集群内 MCP 客户端使用 `http://aliyun-cli-mcp.aliyun-cli.svc.cluster.local:8080/mcp`，并在请求中附带 `Authorization: Bearer <MCP_AUTH_TOKEN>`。

在本机临时验证时，可以转发 Service 端口：

```sh
kubectl -n aliyun-cli port-forward service/aliyun-cli-mcp 8080:8080
```

然后把 MCP endpoint 设为 `http://127.0.0.1:8080/mcp`，并配置相同的 Bearer token。服务器会把常用产品中未弃用的 OpenAPI 操作注册为独立工具，例如 `aliyun___mcp_cli_ecs_DescribeRegions`，参数通过 `cli-input-json` JSON 字符串传入：

```json
{
  "cli-input-json": "{\"RegionId\":\"cn-hangzhou\"}"
}
```

默认工具目录精选 34 个通用云计算、网络、数据库、容器、安全和云管产品，最多注册 1,800 个 OpenAPI 工具，并优先选择元数据重要度较高的操作。其它产品以及未选中的操作仍可通过通用工具 `aliyun___mcp_cli_raw` 调用；该工具的 `command-json` 输入是包含 `command` 参数数组的 JSON 对象。

如果镜像仓库需要登录，先为 namespace 配置 `imagePullSecret`。如果需要集群外访问，请通过 Ingress 或网关配置 TLS 和访问控制，不要直接把未加密的 MCP 端口暴露到公网。
