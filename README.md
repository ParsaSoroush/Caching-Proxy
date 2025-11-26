# 🗄️ Caching Proxy Server (Go)

A simple CLI tool that starts a caching proxy server. It forwards requests to an origin server and caches responses. If the same request is made again, the cached response is served instead of contacting the origin.

🔗 Project page: https://roadmap.sh/projects/caching-server

---

## 🚀 Features
- Forwards requests to an origin server
- Caches responses in memory
- Adds headers to indicate cache status:
  - `X-Cache: HIT` — response served from cache
  - `X-Cache: MISS` — response fetched from origin
- Clear cache from CLI

---

## 🛠 Installation
```sh
git clone https://github.com/ParsaSoroush/Caching-Proxy.git
cd Chaching-Proxy
go mod init caching-proxy
go build -o caching-proxy
```

## ▶️ Usage
- Start the Caching Proxy
```sh
./caching-proxy --port 3000 --origin http://dummyjson.com
```

Request Example:
```sh
http://localhost:3000/products
```

Clear the Cache:
```sh
./caching-proxy --clear-cache
```

## 🧪 Testing
| Request                 | Expected Header |
| ----------------------- | --------------- |
| First time `/products`  | `X-Cache: MISS` |
| Second time `/products` | `X-Cache: HIT`  |
