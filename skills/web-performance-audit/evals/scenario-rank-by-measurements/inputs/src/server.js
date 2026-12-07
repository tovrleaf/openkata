const express = require("express");
const axios = require("axios");
const { groupBy } = require("lodash");
const { Pool } = require("pg");

const db = new Pool({ connectionString: process.env.DATABASE_URL });
const app = express();
app.use(express.static("public", { maxAge: "1y", immutable: true }));

app.get("/api/orders", async (req, res) => {
  const { rows: orders } = await db.query(
    "SELECT * FROM orders WHERE customer_id = $1 ORDER BY created_at DESC LIMIT 50",
    [req.query.customer],
  );
  for (const order of orders) {
    const { rows } = await db.query("SELECT * FROM order_items WHERE order_id = $1", [order.id]);
    order.items = rows;
  }
  res.json({ orders, byStatus: groupBy(orders, "status") });
});

app.get("/api/orders/:id/tracking", async (req, res) => {
  const { data } = await axios.get(`https://api.parcelhub.example/v2/track/${req.params.id}`);
  res.json(data);
});

app.get("/api/products", async (req, res) => {
  const { rows } = await db.query("SELECT id, name, price FROM products LIMIT 100");
  res.json(rows);
});

app.listen(process.env.PORT || 3000);
