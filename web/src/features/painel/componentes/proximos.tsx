import type { PainelEmpresarial } from "../api/painel";
import { dinheiro, textoDoVencimento } from "../formatacao";
import { Bloco, LinkDoBloco } from "./pecas";

type Parcela = PainelEmpresarial["proximasParcelas"][number];

function subtitulo(parcelas: readonly Parcela[]): string {
  if (parcelas.length === 0) return "Nenhuma parcela vence nesta janela";
  const soma = parcelas.reduce((s, p) => s + p.centavos, 0);
  const palavra = parcelas.length === 1 ? "parcela" : "parcelas";
  return `${parcelas.length} ${palavra} · ${dinheiro(soma)}`;
}

// spec 072, cenário 13: até 6 parcelas, cliente, quando vence e quanto
export function ProximosSeteDias({ dados }: { dados: PainelEmpresarial }) {
  const parcelas = dados.proximasParcelas;
  return (
    <Bloco
      icone="calendario"
      titulo="Entra nos próximos 7 dias"
      subtitulo={subtitulo(parcelas)}
      acao={<LinkDoBloco href="/financeiro">Financeiro</LinkDoBloco>}
    >
      {parcelas.length === 0 ? (
        <p className="py-2 text-sm text-muted-foreground">
          Nada a receber na próxima semana pelo que está cadastrado.
        </p>
      ) : (
        <div className="grid gap-1.5 sm:grid-cols-2">
          {parcelas.map((p) => (
            <div
              key={p.parcelaId}
              className="flex min-h-9 min-w-0 items-center gap-3 rounded-md bg-muted/70 px-2.5 py-1.5"
            >
              <div className="min-w-0 flex-1">
                <p className="truncate text-sm font-medium">{p.cliente}</p>
                <p className="text-[11px] text-muted-foreground">
                  {textoDoVencimento(p.vencimento, dados.hoje)}
                </p>
              </div>
              <span className="shrink-0 text-sm font-medium tabular-nums">
                {dinheiro(p.centavos)}
              </span>
            </div>
          ))}
        </div>
      )}
    </Bloco>
  );
}
