// Barras em SVG, sem dependência: o mesmo caminho da curva do painel Empresarial.
export interface Barra {
  rotulo: string;
  dica: string;
  partes: readonly { valor: number; cor: string }[];
}

function Coluna(p: { barra: Barra; i: number; largura: number; altura: number; max: number }) {
  const alturas = p.barra.partes.map((parte) => (parte.valor / p.max) * (p.altura - 4));
  return (
    <g>
      <title>{p.barra.dica}</title>
      {p.barra.partes.map((parte, j) => {
        const h = alturas[j] ?? 0;
        const acima = alturas.slice(0, j + 1).reduce((s, v) => s + v, 0);
        return (
          <rect
            key={j}
            x={p.i * p.largura + p.largura * 0.15}
            y={p.altura - acima}
            width={p.largura * 0.7}
            height={h}
            className={parte.cor}
          />
        );
      })}
    </g>
  );
}

export function BarrasVerticais({
  barras,
  altura = 180,
}: {
  barras: readonly Barra[];
  altura?: number;
}) {
  const max = Math.max(1, ...barras.map((b) => b.partes.reduce((s, p) => s + p.valor, 0)));
  const largura = 100 / Math.max(1, barras.length);
  return (
    <div>
      <svg
        viewBox={`0 0 100 ${altura}`}
        preserveAspectRatio="none"
        className="w-full"
        style={{ height: altura }}
        role="img"
        aria-label="Gráfico de barras"
      >
        {barras.map((b, i) => (
          <Coluna key={b.rotulo} barra={b} i={i} largura={largura} altura={altura} max={max} />
        ))}
      </svg>
      <div className="mt-1 flex text-[10px] text-muted-foreground">
        {barras.map((b) => (
          <span key={b.rotulo} className="flex-1 truncate text-center tabular-nums">
            {b.rotulo}
          </span>
        ))}
      </div>
    </div>
  );
}

export function BarrasHorizontais({
  itens,
  cor,
}: {
  itens: readonly { nome: string; total: number }[];
  cor: string;
}) {
  const max = Math.max(1, ...itens.map((i) => i.total));
  return (
    <ul className="space-y-2">
      {itens.map((i) => (
        <li key={i.nome} className="flex items-center gap-3 text-sm">
          <span className="w-28 shrink-0 truncate">{i.nome}</span>
          <span className="h-3 flex-1 rounded-sm bg-muted">
            <span
              className={`block h-3 rounded-sm ${cor}`}
              style={{ width: `${(i.total / max) * 100}%` }}
            />
          </span>
          <span className="w-8 text-right tabular-nums">{i.total}</span>
        </li>
      ))}
    </ul>
  );
}
