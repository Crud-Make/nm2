import { expect, test } from "vitest";

import { pioras } from "./arquitetura.mjs";

const medidas = (funcoes) => ({
  "linhas da função": funcoes,
  "linhas do arquivo": Object.fromEntries(
    Object.keys(funcoes).map((f) => [f.split(" › ")[0], 100]),
  ),
});
const comparar = (antes, agora) =>
  pioras(medidas(antes), medidas(agora), (metrica) =>
    metrica === "linhas da função" ? 40 : 250,
  ).map(({ nome, era, n }) => `${nome}: ${era} → ${n}`);

test.each([
  ["nova e acima do limite", {}, { "a/x.ts › f": 70 }, ["a/x.ts › f: 0 → 70"]],
  ["era grande e cresceu", { "a/x.ts › f": 70 }, { "a/x.ts › f": 71 }, ["a/x.ts › f: 70 → 71"]],
  ["era grande e não cresceu", { "a/x.ts › f": 70 }, { "a/x.ts › f": 70 }, []],
  ["cresceu abaixo do limite", { "a/x.ts › f": 10 }, { "a/x.ts › f": 40 }, []],
  ["só mudou de pasta", { "a/x.ts › f": 70 }, { "b/x.ts › f": 70 }, []],
  ["mudou de pasta e cresceu", { "a/x.ts › f": 70 }, { "b/x.ts › f": 80 }, ["b/x.ts › f: 70 → 80"]],
  [
    "cópia: a de antes continua lá",
    { "a/x.ts › f": 70 },
    { "a/x.ts › f": 70, "b/x.ts › f": 70 },
    ["b/x.ts › f: 0 → 70"],
  ],
  [
    "anônima de outro arquivo não serve de antes",
    { "a/x.ts › anônima": 70 },
    { "b/y.ts › anônima": 70 },
    ["b/y.ts › anônima: 0 → 70"],
  ],
])("%s", (_caso, antes, agora, esperado) => {
  expect(comparar(antes, agora)).toEqual(esperado);
});
