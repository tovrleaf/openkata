import { getDeals } from "../lib/deals";
import { regionCounts } from "../lib/regions";

export default async function Home() {
  const deals = await getDeals();
  const counts = await regionCounts();
  return (
    <main>
      <section className="hero">
        <img src="/img/hero-fjord.png" alt="A fjord at sunrise" width="1600" height="900" />
        <h1>Find your next trip</h1>
      </section>
      <ul className="deals">
        {deals.map((d) => (
          <li key={d.id}>
            <img src={d.thumb} alt={d.title} width="320" height="200" loading="lazy" />
            {d.title}: {counts[d.region]} trips
          </li>
        ))}
      </ul>
    </main>
  );
}
