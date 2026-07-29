# 测试账号

用于小程序端和 Web 端登录测试。

| 用户名 | 密码 | 昵称 |
|--------|------|------|
| test1  | test1234 | 测试用户1 |
| test2  | test1234 | 测试用户2 |
| test3  | test1234 | 测试用户3 |

## 使用方式

### 小程序端
在登录页点击对应的测试账号按钮，或输入用户名/密码登录。

### Web 端
在登录页输入用户名和密码即可。

### API 测试
```bash
curl -X POST http://localhost:8080/api/auth/username-login \
  -H "Content-Type: application/json" \
  -d '{"username":"test1","password":"test1234"}'
```

## 注意事项
- 测试账号密码均为 `test1234`
- 密码使用 bcrypt 哈希存储
- 测试账号在服务器启动时自动创建（如不存在）
- 测试账号仅供开发调试使用
