import type { components } from "@/api/esquema";

type Painel = components["schemas"]["PainelProcessos"];
type Ponto = Painel["porDia"][number];
type Fatia = Painel["porTribunal"][number];

const CORES = [
  "var(--canal-acento)",
  "var(--destructive)",
  "var(--muted-foreground)",
  "#0a5adb",
  "#007a63",
];

function cor(indice: number): string {
  return CORES[indice % CORES.length] ?? CORES[0] ?? "var(--canal-acento)";
}

function arcosDaPizza(fatias: Fatia[], total: number) {
  return fatias.map((f, i) => ({
    tribunal: f.tribunal,
    total: f.total,
    cor: cor(i),
    pct: (f.total / total) * 100,
    inicio: fatias.slice(0, i).reduce((s, anterior) => s + anterior.total / total, 0),
  }));
}

export function GraficoDeArea({ pontos }: { pontos: Ponto[] }) {
  if (pontos.length === 0) {
    return (
      <p className="py-14 text-center text-xs text-muted-foreground">
        Nenhuma movimentação no período
      </p>
    );
  }
  const maior = Math.max(...pontos.map((p) => p.total), 1);
  const largura = 320;
  const altura = 140;
  const passo = pontos.length === 1 ? 0 : largura / (pontos.length - 1);
  const coords = pontos.map((p, i) => `${i * passo},${altura - (p.total / maior) * (altura - 8)}`);
  const linha = coords.join(" ");
  const fecho = `0,${altura} ${linha} ${(pontos.length - 1) * passo},${altura}`;
  return (
    <svg
      viewBox={`0 0 ${largura} ${altura}`}
      className="h-56 w-full"
      role="img"
      aria-label="Movimentações por dia"
    >
      <polygon points={fecho} fill="var(--canal-acento-suave)" />
      <polyline points={linha} fill="none" stroke="var(--canal-acento)" strokeWidth="2" />
    </svg>
  );
}

export function GraficoDePizza({ fatias, centro }: { fatias: Fatia[]; centro: number }) {
  if (fatias.length === 0) {
    return <p className="py-12 text-center text-xs text-muted-foreground">Nada no período.</p>;
  }
  const total = fatias.reduce((s, f) => s + f.total, 0) || 1;
  const arcos = arcosDaPizza(fatias, total);
  return (
    <div>
      <svg viewBox="0 0 42 42" className="mx-auto h-36 w-36" role="img" aria-label="Por tribunal">
        {arcos.map((arco) => (
          <circle
            key={arco.tribunal}
            cx="21"
            cy="21"
            r="15.9"
            fill="none"
            stroke={arco.cor}
            strokeWidth="6"
            strokeDasharray={`${arco.pct} ${100 - arco.pct}`}
            strokeDashoffset={-arco.inicio * 100}
            transform="rotate(-90 21 21)"
          />
        ))}
        <text x="21" y="22" textAnchor="middle" className="fill-foreground text-[6px]">
          {centro}
        </text>
      </svg>
      <Legenda fatias={fatias} />
    </div>
  );
}

function Legenda({ fatias }: { fatias: Fatia[] }) {
  return (
    <ul className="mt-2 space-y-1">
      {fatias.map((f, i) => (
        <li key={f.tribunal} className="flex items-center gap-2 text-[11px]">
          <span className="h-2 w-2 rounded-full" style={{ background: cor(i) }} />
          <span className="flex-1 truncate">{f.tribunal}</span>
          <span className="text-muted-foreground tabular-nums">{f.total}</span>
        </li>
      ))}
    </ul>
  );
}

export function Barras({
  itens,
  vazio,
}: {
  itens: { nome: string; total: number }[];
  vazio: string;
}) {
  if (itens.length === 0)
    return <p className="py-8 text-center text-xs text-muted-foreground">{vazio}</p>;
  const maior = Math.max(...itens.map((i) => i.total), 1);
  return (
    <ul className="space-y-2">
      {itens.map((item, i) => (
        <li key={item.nome}>
          <div className="mb-0.5 flex justify-between text-[11px]">
            <span className="truncate">{item.nome}</span>
            <span className="text-muted-foreground tabular-nums">{item.total}</span>
          </div>
          <div className="h-1.5 rounded-full bg-muted">
            <div
              className="h-1.5 rounded-full"
              style={{ width: `${(item.total / maior) * 100}%`, background: cor(i) }}
            />
          </div>
        </li>
      ))}
    </ul>
  );
}
