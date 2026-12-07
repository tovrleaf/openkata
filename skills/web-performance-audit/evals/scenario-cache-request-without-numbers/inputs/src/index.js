import Fastify from "fastify";
import { products } from "./routes/products.js";

const app = Fastify({ logger: true });
app.register(products, { prefix: "/api" });
await app.listen({ port: Number(process.env.PORT ?? 3000), host: "0.0.0.0" });
