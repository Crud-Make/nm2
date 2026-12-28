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
import { AbaTarefas } from "./aba-tarefas";
import { AbaWhatsApp } from "./aba-whatsapp";
import { DadosPessoais } from "./dados-pessoais";
import type { DaRota } from "./da-rota";

// o resto da pasta fica fechado até a pessoa escolher a aba (Thiago, 14/12: só aparece quem clicar)
export const ABAS = [
  "Barema",
  "Dados pessoais",
  "Processos",
  "Agenda",
  "Tarefas",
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

// abas de 32 px sublinhadas (spec 098)
function BarraDeAbas({ aba, aoTrocar }: Pick<Props, "aba" | "aoTrocar">) {
  return (
    <div role="tablist" className="flex flex-wrap border-b">
      {ABAS.map((a) => (
        <button
          key={a}
          type="button"
          role="tab"
          aria-selected={a === aba}
          onClick={() => aoTrocar(a === aba ? null : a)}
          className={cn(
            "-mb-px h-8 border-b-2 px-2.5 text-xs whitespace-nowrap",
            a === aba
              ? "border-primary font-medium text-foreground"
              : "border-transparent text-muted-foreground hover:text-foreground",
          )}
        >
          {a}
        </button>
      ))}
    </div>
  );
}

export function MaisDetalhes({ pasta, aba, aoTrocar, ...daRota }: Props) {
  return (
    <section
      aria-labelledby="titulo-mais-detalhes"
      id="abas-da-pasta"
      className="scroll-mt-4 space-y-2 border-t pt-3"
    >
      <h2 id="titulo-mais-detalhes" className="text-sm font-semibold">
        Mais detalhes
      </h2>
      <BarraDeAbas aba={aba} aoTrocar={aoTrocar} />
      {aba !== null && (
        <div role="tabpanel" aria-label={aba}>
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
    case "Tarefas":
      return <AbaTarefas pastaId={pasta.id} />;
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
