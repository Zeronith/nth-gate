// user-service.js — run on port 3000
const http = require("http")
http.createServer((req, res) => {
    res.end("Hello from User Service!")
}).listen(3000, () => console.log("User service running on 3000"))