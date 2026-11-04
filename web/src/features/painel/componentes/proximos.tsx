import type { PainelEmpresarial } from "../api/painel";
import { dinheiro, textoDoVencimento } from "../formatacao";
import { Bloco, LinkDoBloco } from "./pecas";

function totais(dias: PainelEmpresarial["proximosSeteDias"]): {
  centavos: number;
  parcelas: number;
} {
  let centavos = 0;
  let parcelas = 0;
  for (const dia of dias) {
    centavos += dia.centavos;
    parcelas += dia.parcelas;
  }
  return { centavos, parcelas };
}

function subtitulo(dias: PainelEmpresarial["proximosSeteDias"]): string {
  if (dias.length === 0) return "Nenhuma parcela vence nesta janela";
  const soma = totais(dias);
  const palavra = soma.parcelas === 1 ? "parcela" : "parcelas";
  return `${soma.parcelas} ${palavra} · ${dinheiro(soma.centavos)}`;
}

export function ProximosSeteDias({ dados }: { dados: PainelEmpresarial }) {
  const dias = dados.proximosSeteDias;
  return (
    <Bloco
      icone="calendario"
      titulo="Entra nos próximos 7 dias"
      subtitulo={subtitulo(dias)}
      acao={<LinkDoBloco href="/financeiro">Financeiro</LinkDoBloco>}
    >
      {dias.length === 0 ? (
        <p className="py-4 text-sm text-muted-foreground">
          Nada a receber na próxima semana pelo que está cadastrado.
        </p>
      ) : (
        <div className="grid gap-1.5 sm:grid-cols-2">
          {dias.map((dia) => (
            <div
              key={dia.data}
              className="flex min-w-0 items-center gap-3 rounded-lg bg-muted/70 px-3 py-2"
            >
              <div className="min-w-0 flex-1">
                <p className="text-sm font-medium">{textoDoVencimento(dia.data, dados.hoje)}</p>
                <p className="text-[11px] text-muted-foreground">
                  {dia.parcelas === 1 ? "1 parcela" : `${dia.parcelas} parcelas`}
                </p>
              </div>
              <span className="shrink-0 text-sm font-medium tabular-nums">
                {dinheiro(dia.centavos)}
              </span>
            </div>
          ))}
        </div>
      )}
    </Bloco>
  );
}
