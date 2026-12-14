import { cn } from "cn";

import type { Pasta } from "../api/pasta";
import { AbaAgenda } from "./aba-agenda";
import { AbaFinanceiro } from "./aba-financeiro";
import { AbaMinutoNM } from "./aba-minutonm";
import { AbaProcessos } from "./aba-processos";
import { AbaProducaoJuridica } from "./aba-producao-juridica";
import { AbaWhatsApp } from "./aba-whatsapp";
import { DadosPessoais } from "./dados-pessoais";
import type { DaRota } from "./da-rota";

// as abas que já existiam, numa barra discreta abaixo dos documentos (spec 074, cenário 6)
export const ABAS = [
  "Processos",
  "Agenda",
  "Produção Jurídica",
  "Financeiro",
  "WhatsApp",
  "MinutoNM",
  "Dados pessoais",
] as const;
export type Aba = (typeof ABAS)[number];

type Props = Omit<DaRota, "conversa"> & {
  pasta: Pasta;
  aba: Aba;
  aoTrocar: (aba: Aba) => void;
};

export function MaisDetalhes({ pasta, aba, aoTrocar, ...daRota }: Props) {
  return (
    <section
      aria-label="Mais detalhes"
      id="abas-da-pasta"
      className="space-y-3"
    >
      <div role="tablist" className="flex gap-1 overflow-x-auto border-b">
        {ABAS.map((a) => (
          <button
            key={a}
            type="button"
            role="tab"
            aria-selected={a === aba}
            onClick={() => aoTrocar(a)}
            className={cn(
              "-mb-px shrink-0 border-b-2 px-3 py-2 text-xs",
              a === aba
                ? "border-foreground font-medium text-foreground"
                : "border-transparent text-muted-foreground hover:text-foreground",
            )}
          >
            {a}
          </button>
        ))}
      </div>
      <div role="tabpanel" aria-label={aba}>
        <Conteudo aba={aba} pasta={pasta} daRota={daRota} aoIrPara={aoTrocar} />
      </div>
    </section>
  );
}

function Conteudo({
  aba,
  pasta,
  daRota: r,
  aoIrPara,
}: {
  aba: Aba;
  pasta: Pasta;
  daRota: Omit<DaRota, "conversa">;
  aoIrPara: (aba: Aba) => void;
}) {
  switch (aba) {
    case "Dados pessoais":
      return <DadosPessoais pasta={pasta} ligacoes={r.ligacoes} />;
    case "Produção Jurídica":
      return <AbaProducaoJuridica pasta={pasta} />;
    case "Processos":
      return <AbaProcessos pasta={pasta} aoAbrir={r.aoAbrirProcesso} />;
    case "Agenda":
      return (
        <AbaAgenda pastaId={pasta.id} aoAbrirAudiencia={r.aoAbrirAudiencia} />
      );
    case "Financeiro":
      return <AbaFinanceiro pastaId={pasta.id} />;
    case "WhatsApp":
      return (
        <AbaWhatsApp
          pasta={pasta}
          aoAbrirConversa={r.aoAbrirConversa}
          aoIrParaDados={() => aoIrPara("Dados pessoais")}
        />
      );
    case "MinutoNM":
      return <AbaMinutoNM pasta={pasta} minutas={r.minutas} />;
  }
}
