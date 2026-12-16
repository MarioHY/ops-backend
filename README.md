## 脚手架
```
这是一个脚手架项目，可以根据这个项目去生产一个基础框架
```

目前使用到的pkg
```cmd
go get github.com/gin-gonic/gin
go get github.com/spf13/viper
go get github.com/sirupsen/logrus
go get github.com/golang-jwt/jwt/v5
```

## go语言服务部署
### 如何部署
1. 获取代码
2. 编译成一个二进制包
3. ./二进制包 --> 镜像
4. 推送到镜像仓库
5. docker run 
6. yaml
### 1.1 使用docker部署
#### 代码编译
window编译
```cmd
SET CGO_ENABLED=0
SET GOOS=linux
SET GOARCH=amd64
go build -o demo main.go
SET GOOS=windows
SET GOARCH=amd64
SET CGO_ENABLED=1
# 上传二进制包到服务器
```
> vi Dockerfile
```Dockerfile
FROM golang:1.27-alpine as builder
ENV GOPROXY=https://goproxy.cn,direct
WORKDIR /app
COPY . .
RUN go build -o demo main.go

FROM alpine:latest
WORKDIR /root/
COPY --from=builder /app/demo .
EXPOSE 8080
ENTRYPOINT ["./demo"]
```
```bash
docker build -t 192.168.29.14/app/demo:v1.0 .
```
> 测试
```bash
docker run -it --rm -p 8080:8080 192.168.29.14/app/demo:v1.0
```
```bash
docker login 192.168.29.14 -u user -p 123456@Qq
docker push 192.168.29.14/app/demo:v1.0
```

### 1.2 使用k8s部署
> vi deploy-svc.yaml
```yaml
apiVersion: v1
kind: Service
metadata:
  name: demo
  labels:
    app: demo
spec:
  type: NodePort
  ports:
    - name: http
      port: 8080
      protocol: TCP
      targetPort: 8080
      nodePort: 30080
  selector:
    app: demo
---
apiVersion: apps/v1
kind: Deployment
metadata:
  name: demo
  labels:
    app: demo
spec:
  replicas: 1
  selector:
    matchLabels:
      app: demo
  strategy:
    rollingUpdate:
      maxSurge: 1
      maxUnavailable: 0
    type: RollingUpdate
  template:
    metadata:
      labels:
        app: demo
    spec:
      affinity: {}
      containers:
        - env:
            - name: TZ
              value: Asia/Shanghai
            - name: LANG
              value: C.UTF-8
            - name: GIN_MODE
              value: release
            - name: LOG_LEVEL
              value: debug
            - name: USERNAME
              value: "DF3578910290587A3E4B504039E013C5"
            - name: PASSWORD
              value: "1A1DC91C907325C69271DDF0C944BC72"
          name: demo
          image: 192.168.29.14/app/demo:v1.0
          ports:
            - name: web
              containerPort: 8080
              protocol: TCP
          lifecycle: {}
          livenessProbe:
            failureThreshold: 2
            initialDelaySeconds: 10
            periodSeconds: 10
            successThreshold: 1
            tcpSocket:
              port: 8080
            timeoutSeconds: 2
          readinessProbe:
            failureThreshold: 2
            initialDelaySeconds: 10
            periodSeconds: 10
            successThreshold: 1
            tcpSocket:
              port: 8080
            timeoutSeconds: 2
          resources:
            limits:
              cpu: 1
              memory: 1024Mi
            requests:
              cpu: 200m
              memory: 256Mi
      restartPolicy: Always
```
```bash
kubectl apply -f deploy-svc.yaml
```


### 测试环境自测权限开放
```
go get -u "github.com/gin-contrib/cors"
```