import { useEditor } from "@tiptap/react";
import { useState } from "react";

import { ehStatus } from "@/api/erro";
import { Button } from "@/ui/button";
import { Carregando, EstadoErro, EstadoVazio, Esqueleto } from "@/ui/estado";

import { MarcaSigilosa } from "../../componentes/marca-sigilosa";
import { GerarMinutaComOrigem } from "../../componentes/modo-da-minuta";
import { TelaDaConversa } from "../../componentes/tela-da-conversa";
import { TelaDoRoteiro } from "../../componentes/tela-do-roteiro";
import { modoDe, NOMES_DO_MODO } from "../../formatacao";
import { useMinuta, type Minuta } from "../api/minuta";
import "../editor.css";
import { extensoes } from "../extensoes";
import { Comentarios } from "./comentarios";
import { Exportar } from "./exportar";
import { FolhaDaMinuta } from "./folha-da-minuta";
import { HistoricoDeVersoes } from "./historico-de-versoes";
import { OQueMudou } from "./o-que-mudou";
import { EtapaDaGeracao, SobreAGeracao } from "./sobre-a-geracao";
import { Sugestao } from "./sugestao";

function Cabecalho({
  minuta,
  historico,
  aoAlternar,
}: {
  minuta: Minuta;
  historico: boolean;
  aoAlternar: () => void;
}) {
  return (
    <header className="flex flex-wrap items-start justify-between gap-3">
      <div>
        <div className="flex items-center gap-2">
          <h1 className="text-[15px] font-semibold">{minuta.titulo}</h1>
          {minuta.sigilosa === true && <MarcaSigilosa />}
        </div>
        <p className="text-xs text-muted-foreground tabular-nums">
          Rascunho para revisão · versão {minuta.versaoAtual}
        </p>
        <SobreAGeracao minuta={minuta} />
      </div>
      <div className="flex flex-wrap items-start gap-2">
        <GerarMinutaComOrigem minuta={minuta} />
        <Button variante="fantasma" className="h-8" aria-pressed={historico} onClick={aoAlternar}>
          {historico ? "Fechar histórico" : "Ver histórico"}
        </Button>
        <Exportar minutaId={minuta.id} titulo={minuta.titulo} />
      </div>
    </header>
  );
}

function MinutaPronta({ minuta }: { minuta: Minuta }) {
  const [historico, setHistorico] = useState(false);
  const descartada = minuta.estado === "descartada";
  const editor = useEditor({
    extensions: extensoes,
    content: minuta.conteudo ?? "",
    editable: !descartada,
  });
  return (
    <div className="mx-auto max-w-[1100px] space-y-3 p-4">
      <Cabecalho
        minuta={minuta}
        historico={historico}
        aoAlternar={() => setHistorico(!historico)}
      />
      <p className="border-l-2 border-atencao bg-atencao-fundo px-3 py-1.5 text-sm text-atencao">
        Confira nomes de terceiros antes de usar. Trechos marcados com [CONFERIR] precisam de
        pesquisa.
      </p>
      <div className="grid gap-4 lg:grid-cols-[1fr_300px]">
        <FolhaDaMinuta minuta={minuta} editor={editor} />
        <aside
          aria-label="Revisão"
          className="space-y-4 rounded-xl border border-border bg-card p-3"
        >
          {minuta.aderencia === "molde" && <OQueMudou minuta={minuta} />}
          {!descartada && <Sugestao editor={editor} minutaId={minuta.id} />}
          <Comentarios editor={editor} />
          {historico && (
            <section aria-label="Histórico de versões">
              <HistoricoDeVersoes minutaId={minuta.id} />
            </section>
          )}
        </aside>
      </div>
    </div>
  );
}

export function EditorDaMinuta({ minutaId }: { minutaId: string }) {
  const minuta = useMinuta(minutaId);
  if (minuta.isPending) {
    return (
      <Carregando rotulo="Carregando minuta">
        <div className="mx-auto max-w-[760px] space-y-3 p-4">
          <Esqueleto className="h-6 w-1/2" />
          <Esqueleto className="h-96 w-full" />
        </div>
      </Carregando>
    );
  }
  if (minuta.isError) {
    if (ehStatus(minuta.error, 404)) return <EstadoVazio titulo="Minuta não encontrada" />;
    return (
      <EstadoErro mensagem="Não deu para abrir a minuta." aoTentar={() => void minuta.refetch()} />
    );
  }
  const nome = NOMES_DO_MODO[modoDe(minuta.data)].toLowerCase();
  if (minuta.data.estado === "gerando") {
    return (
      <EstadoVazio titulo={`A ${nome} está sendo gerada`}>
        <EtapaDaGeracao minuta={minuta.data} />
      </EstadoVazio>
    );
  }
  if (minuta.data.estado === "aguardando_roteiro") return <RoteiroDaMinuta minutaId={minutaId} />;
  if (minuta.data.estado === "falhou") {
    return (
      <EstadoVazio titulo={`A geração desta ${nome} falhou`}>
        {minuta.data.motivoFalha ?? "Peça de novo pela lista de minutas do cliente."}
      </EstadoVazio>
    );
  }
  // Chat não tem documento: abre a conversa, sem editor nem exportar
  if (modoDe(minuta.data) === "chat") return <TelaDaConversa minuta={minuta.data} />;
  return <MinutaPronta minuta={minuta.data} />;
}

// geração Planejada: antes de escrever, a pessoa aprova o roteiro (spec 056, item 9)
function RoteiroDaMinuta({ minutaId }: { minutaId: string }) {
  return (
    <div className="mx-auto max-w-[760px] p-4">
      <TelaDoRoteiro minutaId={minutaId} />
    </div>
  );
}
