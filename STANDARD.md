# 接口标准化文档

## 后端返回
根据不同数据返回不同`JSON`
* 常规
```yaml
{
    status: 200,
    message: "提示信息",
    data: {
        数据/无数据
    }
}
```
* 相关单资源
```yaml
{
    status: 200,
    message: "提示信息",
    data: {
        item:{

        }
    }
}
```
* 相关多资源
```yaml
    status: 200,
    message: "提示信息",
    data: {
        items:[

        ]
    }
```

## 集群信息存储
暂定信息直接存储到k8s集群的etcd中，不用额外数据库中间件,后续考虑改sqlite
```yaml
apiVersion: v1
kind: Secret
metadata:
  name: 集群ID
  labels:
    metadata: true
  annotations:
    displayName: "显示名称"
    city: "城市"
    district: "区"
type: generic
data: 
  kubeconfig: xxxx
```
