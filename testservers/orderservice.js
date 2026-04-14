// order-service.js — run on port 4000
const http = require("http")
http.createServer((req, res) => {
    res.end("Hello from Order Service!")
}).listen(4000, () => console.log("Order service running on 4000"))