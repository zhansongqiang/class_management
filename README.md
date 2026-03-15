# 班级管理系统

九年一贯制学校班级综合管理平台，支持评分管理、统计分析、用户管理等功能。

## 技术栈

### 后端
- **Go 1.22** - 编程语言
- **Gin** - Web框架
- **GORM** - ORM框架
- **SQLite (WAL模式)** - 数据库
- **JWT** - 身份认证

### 前端
- **Vue 3** - 前端框架
- **TypeScript** - 类型支持
- **Vite** - 构建工具
- **Element Plus** - PC端UI组件库
- **Vant** - 移动端UI组件库
- **Pinia** - 状态管理
- **Vue Router** - 路由管理

## 项目结构

```
class_management/
├── server/                     # 后端代码
│   ├── cmd/server/main.go     # 入口文件
│   ├── internal/
│   │   ├── config/            # 配置管理
│   │   ├── controller/        # 控制器
│   │   ├── middleware/        # 中间件
│   │   ├── model/             # 数据模型
│   │   ├── router/            # 路由
│   │   └── utils/             # 工具函数
│   ├── data/                  # 数据库文件目录
│   ├── uploads/               # 上传文件目录
│   ├── .env                   # 环境配置
│   └── go.mod                 # Go依赖
│
├── client/                    # 前端代码
│   ├── src/
│   │   ├── api/               # API接口
│   │   ├── components/        # 公共组件
│   │   ├── router/            # 路由配置
│   │   ├── stores/            # 状态管理
│   │   ├── styles/            # 样式文件
│   │   ├── utils/             # 工具函数
│   │   └── views/             # 页面组件
│   │       ├── login/         # 登录
│   │       ├── dashboard/     # 首页
│   │       ├── score/         # 评分管理
│   │       ├── stats/         # 统计分析
│   │       ├── class/         # 班级管理
│   │       └── user/          # 用户管理
│   └── vite.config.ts         # Vite配置
│
└── README.md
```

## 快速开始

### 环境要求

- Go 1.22+
- Node.js 18+
- npm 或 pnpm

### 后端启动

```bash
cd server

# 安装依赖
go mod tidy

# 启动服务
go run cmd/server/main.go
```
#重启后端服务
：如果后端正在运行，先停止再重启

  # Windows 查找并停止占用端口的进程（默认端口 8080）
  netstat -ano | findstr :8080
  taskkill /PID 11876 /F

  # 然后重新启动
  cd D:\coding\class_management\server
  go run cmd/server/main.go

后端默认运行在 http://localhost:8080

### 前端启动

```bash
cd client

# 安装依赖
npm install

# 启动开发服务器
npm run dev
```

前端默认运行在 http://localhost:3000

### 默认管理员账号

- 用户名: `admin`
- 密码: `admin123`

## 功能模块

### 1. 用户管理
- 多角色支持：管理员、校级领导、年级组长、班主任、评分员
- 用户CRUD操作
- 密码重置
- 权限控制

### 2. 班级管理
- 年级管理（一年级到九年级）
- 班级CRUD
- 班主任关联
- 学生人数统计

### 3. 评分管理
- 固定项目：课堂评分、卫生评分、行政巡查、眼操评分、跑操评分
- 自定义项目：支持扩展
- 评分细项管理
- 实时拍照上传
- 移动端友好

### 4. 统计分析
- 周统计
- 月统计
- 学期统计
- 年级报表
- 图表可视化

### 5. 系统功能
- JWT身份认证
- 响应式设计（PC/平板/手机）
- 数据安全
- 定时备份（待实现）

## API 接口

### 认证
- `POST /api/login` - 登录
- `GET /api/user/info` - 获取当前用户信息
- `PUT /api/user/password` - 修改密码

### 用户管理
- `GET /api/users` - 用户列表
- `POST /api/users` - 创建用户
- `PUT /api/users/:id` - 更新用户
- `DELETE /api/users/:id` - 删除用户
- `POST /api/users/:id/reset-password` - 重置密码

### 班级管理
- `GET /api/classes/grades` - 年级列表
- `GET /api/classes` - 班级列表
- `POST /api/classes` - 创建班级
- `PUT /api/classes/:id` - 更新班级
- `DELETE /api/classes/:id` - 删除班级

### 评分管理
- `GET /api/scores/categories` - 评分类别列表
- `POST /api/scores/categories` - 创建类别
- `POST /api/scores/records` - 创建评分记录
- `GET /api/scores/records` - 评分记录列表
- `POST /api/scores/upload` - 上传照片

### 统计分析
- `GET /api/stats/dashboard` - 首页统计
- `GET /api/stats/weekly` - 周统计
- `GET /api/stats/monthly` - 月统计
- `GET /api/stats/semester` - 学期统计
- `GET /api/stats/grade-report` - 年级报表

## 部署说明

### 腾讯云部署

1. **服务器配置**
   - 轻量应用服务器 2核4G
   - CentOS 7.9 或 Ubuntu 20.04

2. **后端部署**
   ```bash
   # 编译
   cd server
   go build -o class-management cmd/server/main.go

   # 使用 systemd 管理服务
   sudo cp deploy/class-management.service /etc/systemd/system/
   sudo systemctl start class-management
   ```

3. **前端部署**
   ```bash
   cd client
   npm run build

   # 使用 nginx 托管静态文件
   ```

4. **Nginx 配置**
   ```nginx
   server {
       listen 80;
       server_name your-domain.com;

       location / {
           root /var/www/class-management;
           try_files $uri $uri/ /index.html;
       }

       location /api {
           proxy_pass http://127.0.0.1:8080;
       }

       location /uploads {
           proxy_pass http://127.0.0.1:8080;
       }
   }
   ```

## 数据安全

1. **访问控制**
   - JWT Token 认证
   - 基于角色的权限控制
   - 密码 bcrypt 加密

2. **数据备份**
   - SQLite 文件定期备份
   - 支持导出为 JSON/Excel
   - 异地备份到腾讯云 COS

## 开发计划

- [ ] 学生信息管理
- [ ] 文明班/双优班自动评选
- [ ] 数据导入导出
- [ ] 定时备份
- [ ] 操作日志
- [ ] 移动端优化
- [ ] 图表可视化增强

## License

MIT
