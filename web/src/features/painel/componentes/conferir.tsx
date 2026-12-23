import type { PainelEmpresarial } from "../api/painel";
import { chegouEm, dinheiro } from "../formatacao";
import { Icone } from "./icones";
import { Bloco, LinkDoBloco } from "./pecas";

function Anel() {
  const raio = 28;
  const volta = 2 * Math.PI * raio;
  return (
    <div className="relative mx-auto size-18">
      <svg viewBox="0 0 72 72" className="size-full -rotate-90" aria-hidden>
        <circle cx="36" cy="36" r={raio} fill="none" className="stroke-muted" strokeWidth="6" />
        <circle
          cx="36"
          cy="36"
          r={raio}
          fill="none"
          className="stroke-primary"
          strokeWidth="6"
          strokeDasharray={`${volta} ${volta}`}
        />
      </svg>
      <span className="absolute inset-0 grid place-items-center text-primary">
        <Icone nome="recibo" className="size-5" />
      </span>
    </div>
  );
}

function Lista({ itens }: { itens: PainelEmpresarial["aConferir"] }) {
  const visiveis = itens.slice(0, 5);
  return (
    <div className="space-y-1.5">
      {visiveis.map((item) => (
        <div
          key={item.id}
          className="flex min-h-9 min-w-0 items-center gap-3 rounded-md bg-muted/70 px-2.5 py-1.5"
        >
          <div className="min-w-0 flex-1">
            <p className="truncate text-sm font-medium">{item.cliente}</p>
            <p className="text-[11px] text-muted-foreground">{chegouEm(item.recebidoEm)}</p>
          </div>
          <span className="shrink-0 text-sm font-medium tabular-nums">
            {dinheiro(item.valorCentavos)}
          </span>
        </div>
      ))}
      {itens.length > 5 && (
        <p className="pt-1 text-[11px] text-muted-foreground">
          e mais {itens.length - 5} no Financeiro.
        </p>
      )}
    </div>
  );
}

export function ComprovantesAConferir({ dados }: { dados: PainelEmpresarial }) {
  const pendentes = dados.aConferir.length > 0;
  return (
    <Bloco
      icone="recibo"
      titulo="Comprovantes a conferir"
      // texto do NM ONE (spec 049, item 5); não é selo de IA
      subtitulo="A IA leu, você decide — nada baixa sozinho"
      tom={pendentes ? "bg-atencao-fundo text-atencao" : "bg-primary/10 text-primary"}
      acao={<LinkDoBloco href="/financeiro">Conferir</LinkDoBloco>}
    >
      {pendentes ? (
        <Lista itens={dados.aConferir} />
      ) : (
        <div className="py-8 text-center">
          <Anel />
          <p className="mt-3 text-sm text-muted-foreground">
            Nenhum comprovante esperando. Tudo conferido.
          </p>
        </div>
      )}
    </Bloco>
  );
}
