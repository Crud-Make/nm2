import { cn } from "cn";

import type { Pasta } from "../api/pasta";
import { AbaAgenda } from "./aba-agenda";
import { AbaBarema } from "./aba-barema";
import { AbaHistorico } from "./aba-historico";
import { AbaPendencias } from "./aba-pendencias";
import { AbaFinanceiro } from "./aba-financeiro";
import { AbaMinutoNM } from "./aba-minutonm";
import { AbaProcessos } from "./aba-processos";
import { AbaProducaoJuridica } from "./aba-producao-juridica";
import { AbaWhatsApp } from "./aba-whatsapp";
import { DadosPessoais } from "./dados-pessoais";
import type { DaRota } from "./da-rota";

// o resto da pasta fica fechado até a pessoa escolher a aba (Thiago, 14/12: só aparece quem clicar)
export const ABAS = [
  "Barema",
  "Dados pessoais",
  "Processos",
  "Agenda",
  "Produção Jurídica",
  "Financeiro",
  "WhatsApp",
  "MinutoNM",
  "Pendências",
  "Histórico",
] as const;
export type Aba = (typeof ABAS)[number];

// ?aba= da rota (spec 096): "barema", "pendencias", "producao-juridica"... sem acento, com hífen
const slug = (aba: string) =>
  aba
    .normalize("NFD")
    .replace(/[\u0300-\u036f]/g, "")
    .toLowerCase()
    .replaceAll(" ", "-");
export function abaDaBusca(busca: string | undefined): Aba | null {
  return ABAS.find((a) => slug(a) === busca) ?? null;
}

type Props = Omit<DaRota, "conversa"> & {
  pasta: Pasta;
  aba: Aba | null;
  aoTrocar: (aba: Aba | null) => void;
};

export function MaisDetalhes({ pasta, aba, aoTrocar, ...daRota }: Props) {
  return (
    <section
      aria-labelledby="titulo-mais-detalhes"
      id="abas-da-pasta"
      className="scroll-mt-4 space-y-3 border-t pt-5"
    >
      <h2 id="titulo-mais-detalhes" className="text-base font-semibold">
        Mais detalhes
      </h2>
      <div role="tablist" className="flex flex-wrap gap-1.5">
        {ABAS.map((a) => (
          <button
            key={a}
            type="button"
            role="tab"
            aria-selected={a === aba}
            onClick={() => aoTrocar(a === aba ? null : a)}
            className={cn(
              "rounded-md border px-2.5 py-1 text-xs",
              a === aba
                ? "border-foreground bg-foreground font-medium text-background"
                : "text-muted-foreground hover:bg-pairar hover:text-foreground",
            )}
          >
            {a}
          </button>
        ))}
      </div>
      {aba !== null && (
        <div role="tabpanel" aria-label={aba} className="pt-1">
          <Conteudo
            aba={aba}
            pasta={pasta}
            daRota={daRota}
            aoIrPara={aoTrocar}
          />
        </div>
      )}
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
    case "Barema":
      return <AbaBarema pastaId={pasta.id} />;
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
    case "Pendências":
      return <AbaPendencias pastaId={pasta.id} admin={r.admin} />;
    case "Histórico":
      return <AbaHistorico pastaId={pasta.id} />;
  }
}
