```
	JWT：JSON Web Token，用于身份验证和授权的开发标准
	JWT分为：头部（Header）、载荷（Payload）和签名（Signature）


	大致工作流程：
	1.当用户成功登录后，服务器会生成一个JWT并返回客户端
	2.客户端将JWT存储到本地
	3.之后每次向服务器请求时都会在请求头中携带JWT
	4.服务器会验证JWT的合法性，并根据其中的信息判断用户的身份和权限，从而决定是否允许用户访问请求的资源

	Header: 表示JWT元数据
		type: JWT
		加密算法alg：HS256、RS256

	Payload: 表示需要传递的数据,如用户ID、权限信息等，常用字段如下：
		Issuer：发行人，缩写iss
		ExpiresAt：过期时间，exp
		Subject：主题信息，sub
		NotBefore：在此时间之前不可以用，nbf
		IssuedAt：发布时间，iat
		ID：JWT的ID，jti
	例如:
		{
			"iss": "mariohy"
			"name": "张三"
			"iat": 1637923783
		}

	Signature：用来对头部和载荷进行签名，以确保数据不被篡改或伪造
		Signature = HMACSHA256(base64Url(header) +. +base64Url(payload), secretKey)

	JWT Token: base64(heaader).base64(payload).Signature



	JWT 登录流程
	登录(用户名、密码)  ------------------>   验证(生成JWT)
	接收并保存         <------------------	  返回JWT Token
	接口请求(JWT Token) ------------------>   验证Token(通过、未通过)
	渲染页面           <------------------	  返回数据
```