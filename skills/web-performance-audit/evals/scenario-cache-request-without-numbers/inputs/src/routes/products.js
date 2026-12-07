import { PrismaClient } from "@prisma/client";

const prisma = new PrismaClient();

export async function products(app) {
  app.get("/products", async (request) => {
    const page = await prisma.product.findMany({
      where: { active: true },
      orderBy: { name: "asc" },
    });
    const result = [];
    for (const product of page) {
      const category = await prisma.category.findUnique({ where: { id: product.categoryId } });
      const stock = await prisma.stock.findFirst({ where: { productId: product.id } });
      result.push({ ...product, category: category.name, inStock: stock.quantity > 0 });
    }
    return result;
  });
}
