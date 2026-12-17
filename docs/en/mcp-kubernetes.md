# Deploy the Alibaba Cloud CLI MCP server on Kubernetes

This guide runs the Alibaba Cloud CLI as a Streamable HTTP MCP server in Kubernetes. The Pod uses AK/SK to call Alibaba Cloud APIs. MCP clients use a separate bearer token to connect to the MCP endpoint.

## Build and push the image

Run `task docker` from the repository root. The task pushes the image to the fixed Harbor repository `msc-prd-ci-harbor.was.ink/digital-infra-ci-prd/infraverse`:

```powershell
task docker
```

`task docker` uses the current Git tag as the image tag. If the repository has no reachable tag, the version script falls back to `v0.0.0`. Make sure that Docker is logged in to the Harbor repository. Use the pushed image and tag in the Deployment.

## Create the credential Secret

Create a namespace:

```sh
kubectl create namespace aliyun-cli
```

Create a Secret for AK/SK and the MCP bearer token. Replace the placeholder values:

```sh
kubectl create secret generic aliyun-credentials \
  --namespace aliyun-cli \
  --from-literal=ALIBABA_CLOUD_ACCESS_KEY_ID='<AK ID>' \
  --from-literal=ALIBABA_CLOUD_ACCESS_KEY_SECRET='<AK secret>' \
  --from-literal=MCP_AUTH_TOKEN='<long-random-token>'
```

`ALIBABA_CLOUD_REGION_ID` is an optional default region; AK/SK authentication does not require it. Pass the region required by an API in the MCP tool call. To set a default for calls that omit an explicit region, you can optionally add `ALIBABA_CLOUD_REGION_ID` to the Secret.

Do not commit real credentials to Git. Kubernetes Secrets are Base64 encoded by default, which is not encryption. Restrict Secret access with RBAC and enable encryption at rest for Secrets. Grant the RAM identity only the API permissions required by your MCP tools.

## Deploy the MCP server

Change `v0.0.0` to the tag you pushed. Save the following manifest as `aliyun-cli-mcp.yaml`:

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

Apply the manifest and wait for the Deployment to become ready:

```sh
kubectl apply -f aliyun-cli-mcp.yaml
kubectl -n aliyun-cli rollout status deployment/aliyun-cli-mcp
kubectl -n aliyun-cli logs deployment/aliyun-cli-mcp
```

MCP clients inside the cluster can connect to `http://aliyun-cli-mcp.aliyun-cli.svc.cluster.local:8080/mcp`. Send `Authorization: Bearer <MCP_AUTH_TOKEN>` with each request.

To test from your workstation, forward the Service port:

```sh
kubectl -n aliyun-cli port-forward service/aliyun-cli-mcp 8080:8080
```

Use `http://127.0.0.1:8080/mcp` as the endpoint and configure the same bearer token in the MCP client. The server registers non-deprecated OpenAPI operations from commonly used products as separate tools. For example, `aliyun___mcp_cli_ecs_DescribeRegions` accepts a JSON string in `cli-input-json`:

```json
{
  "cli-input-json": "{\"RegionId\":\"cn-hangzhou\"}"
}
```

The default catalog curates 34 general cloud infrastructure, networking, database, container, security, and administration products, with a maximum of 1,800 OpenAPI tools. It selects higher-importance operations first. Other products and operations remain available through `aliyun___mcp_cli_raw`, whose `command-json` input is an object containing a `command` argument array.

If the image repository requires authentication, create an `imagePullSecret` in the namespace and reference it from the Pod spec. For access from outside the cluster, configure TLS and access control through an Ingress or gateway. Do not expose the unauthenticated MCP port directly to the public internet.
