import { cn } from "cn";
import { useState } from "react";

import type { Pasta } from "../api/pasta";
import { AbaAgenda } from "./aba-agenda";
import { AbaAnexosEBarema } from "./aba-anexos-e-barema";
import { AbaFinanceiro } from "./aba-financeiro";
import { AbaMinutoNM } from "./aba-minutonm";
import { AbaProcessos } from "./aba-processos";
import { AbaProducaoJuridica } from "./aba-producao-juridica";
import { AbaWhatsApp } from "./aba-whatsapp";
import { DadosPessoais } from "./dados-pessoais";
import type { DaRota } from "./da-rota";
import { Icone } from "./icones";
import { Visao360 } from "./visao-360";

// ordem do NM ONE (ClientePastaPage.tsx:220-230, spec 067 item 11)
const ABAS = [
  "Visão 360º",
  "Dados Pessoais",
  "Anexos & Barema",
  "Produção Jurídica",
  "Processos",
  "Agenda",
  "Financeiro",
  "WhatsApp",
  "MinutoNM",
] as const;
type Aba = (typeof ABAS)[number];

type Props = Omit<DaRota, "conversa"> & { pasta: Pasta; aoFechar: () => void };

// "Mais detalhes": painel lateral com as abas da pasta
export function MaisDetalhes({ pasta, aoFechar, ...daRota }: Props) {
  const [aba, setAba] = useState<Aba>("Visão 360º");
  return (
    <div className="fixed inset-0 z-40 flex justify-end bg-black/40" onClick={aoFechar}>
      <div
        role="dialog"
        aria-modal="true"
        aria-label={`Mais detalhes de ${pasta.nome}`}
        onClick={(e) => e.stopPropagation()}
        onKeyDown={(e) => e.key === "Escape" && aoFechar()}
        className="flex h-full w-full max-w-4xl flex-col border-l bg-background shadow-lg"
      >
        <div className="flex items-center justify-between gap-2 border-b px-4 py-3">
          <h2 className="truncate font-semibold">{pasta.nome}</h2>
          <button
            type="button"
            autoFocus
            aria-label="Fechar mais detalhes"
            onClick={aoFechar}
            className="grid size-8 place-items-center rounded-lg hover:bg-pairar"
          >
            <Icone nome="fechar" />
          </button>
        </div>
        <div role="tablist" className="flex gap-1 overflow-x-auto border-b px-2">
          {ABAS.map((a) => (
            <button
              key={a}
              type="button"
              role="tab"
              aria-selected={a === aba}
              onClick={() => setAba(a)}
              className={cn(
                "-mb-px shrink-0 border-b-2 px-3 py-2 text-xs",
                a === aba
                  ? "border-primary font-medium text-foreground"
                  : "border-transparent text-muted-foreground hover:text-foreground",
              )}
            >
              {a}
            </button>
          ))}
        </div>
        <div role="tabpanel" aria-label={aba} className="min-h-0 flex-1 overflow-y-auto p-4">
          <Conteudo aba={aba} pasta={pasta} daRota={daRota} aoIrPara={setAba} />
        </div>
      </div>
    </div>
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
  const Historico = r.ligacoes;
  const Escanear = r.escanear;
  const escanear = (aoFechar: () => void) => <Escanear pasta={pasta} aoFechar={aoFechar} />;
  switch (aba) {
    case "Visão 360º":
      return (
        <>
          <Visao360 pasta={pasta} />
          {pasta.contatos.map((c) => (
            <div key={c.id} className="mt-4">
              <Historico contatoId={c.id} />
            </div>
          ))}
        </>
      );
    case "Dados Pessoais":
      return <DadosPessoais pasta={pasta} />;
    case "Anexos & Barema":
      return <AbaAnexosEBarema pastaId={pasta.id} escanear={escanear} />;
    case "Produção Jurídica":
      return <AbaProducaoJuridica pasta={pasta} />;
    case "Processos":
      return <AbaProcessos pasta={pasta} aoAbrir={r.aoAbrirProcesso} />;
    case "Agenda":
      return <AbaAgenda pastaId={pasta.id} aoAbrirAudiencia={r.aoAbrirAudiencia} />;
    case "Financeiro":
      return <AbaFinanceiro pastaId={pasta.id} />;
    case "WhatsApp":
      return (
        <AbaWhatsApp
          pasta={pasta}
          aoAbrirConversa={r.aoAbrirConversa}
          aoIrParaDados={() => aoIrPara("Dados Pessoais")}
        />
      );
    case "MinutoNM":
      return <AbaMinutoNM pasta={pasta} minutas={r.minutas} />;
  }
}
