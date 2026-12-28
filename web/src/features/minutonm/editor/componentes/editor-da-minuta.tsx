import { useEditor, type Editor } from "@tiptap/react";
import { useState, type ReactNode } from "react";

import { ehStatus } from "@/api/erro";
import { Button } from "@/ui/button";
import { AvisoDeFalha, Carregando, EstadoErro, EstadoVazio, Esqueleto } from "@/ui/estado";

import { MarcaSigilosa } from "../../componentes/marca-sigilosa";
import { GerarMinutaComOrigem } from "../../componentes/modo-da-minuta";
import { TelaDaConversa } from "../../componentes/tela-da-conversa";
import { TelaDoRoteiro } from "../../componentes/tela-do-roteiro";
import { modoDe, NOMES_DO_MODO } from "../../formatacao";
import { useMinuta, type Minuta } from "../api/minuta";
import "../editor.css";
import { extensoes } from "../extensoes";
import { Comentarios } from "./comentarios";
import { EnviarAoDrive } from "./enviar-ao-drive";
import { Exportar } from "./exportar";
import { FolhaDaMinuta } from "./folha-da-minuta";
import { HistoricoDeVersoes } from "./historico-de-versoes";
import { OQueMudou } from "./o-que-mudou";
import { PainelLateral, type Aba } from "./painel-lateral";
import { EtapaDaGeracao, SobreAGeracao } from "./sobre-a-geracao";
import { Consenso } from "./consenso";
import { Sugestao } from "./sugestao";
import { VisualLawIA } from "./visual-law-ia";
import { useAutocompletar, useAutocompletarLigado } from "./use-autocompletar";
import { useSalvar, type Salvamento } from "./use-salvar";

function Cabecalho({
  minuta,
  historico,
  aoAlternar,
  autocompletar,
  aoAutocompletar,
  sujo,
}: {
  minuta: Minuta;
  sujo: boolean;
  historico: boolean;
  aoAlternar: () => void;
  autocompletar: boolean;
  aoAutocompletar: (v: boolean) => void;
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
        <label className="flex h-8 items-center gap-1.5 text-xs text-muted-foreground">
          <input
            type="checkbox"
            checked={autocompletar}
            onChange={(e) => aoAutocompletar(e.target.checked)}
          />
          Autocompletar (Tab aceita)
        </label>
        <GerarMinutaComOrigem minuta={minuta} />
        <Button variante="fantasma" className="h-8" aria-pressed={historico} onClick={aoAlternar}>
          {historico ? "Fechar histórico" : "Ver histórico"}
        </Button>
        <Exportar minutaId={minuta.id} titulo={minuta.titulo} travado={sujo} />
        <EnviarAoDrive minutaId={minuta.id} sigilosa={minuta.sigilosa === true} travado={sujo} />
        {sujo && (
          <p className="w-full text-right text-xs text-atencao">
            Salve a minuta antes de baixar ou enviar ao Drive.
          </p>
        )}
      </div>
    </header>
  );
}

function Revisao(p: { minuta: Minuta; editor: Editor; historico: boolean }) {
  const { minuta, editor } = p;
  return (
    <>
      {minuta.aderencia === "molde" && <OQueMudou minuta={minuta} />}
      {minuta.estado !== "descartada" && <Sugestao editor={editor} minutaId={minuta.id} />}
      {minuta.estado !== "descartada" && <VisualLawIA editor={editor} minutaId={minuta.id} />}
      {minuta.estado === "pronta" && <Consenso minutaId={minuta.id} />}
      <Comentarios editor={editor} />
      {p.historico && (
        <section aria-label="Histórico de versões">
          <HistoricoDeVersoes minutaId={minuta.id} />
        </section>
      )}
    </>
  );
}

// descartada não conversa nem confere: fica só a revisão
function Lateral(p: {
  minuta: Minuta;
  editor: Editor;
  salvamento: Salvamento;
  revisao: ReactNode;
  aba: Aba;
  aoTrocar: (aba: Aba) => void;
}) {
  if (p.minuta.estado === "descartada") {
    return (
      <aside aria-label="Revisão" className="space-y-4 rounded-xl border border-border bg-card p-3">
        {p.revisao}
      </aside>
    );
  }
  return (
    <PainelLateral
      minutaId={p.minuta.id}
      editor={p.editor}
      salvamento={p.salvamento}
      revisao={p.revisao}
      aba={p.aba}
      aoTrocar={p.aoTrocar}
    />
  );
}

function MinutaPronta({ minuta }: { minuta: Minuta }) {
  const [historico, setHistorico] = useState(false);
  const [aba, setAba] = useState<Aba>("revisao");
  const descartada = minuta.estado === "descartada";
  const editor = useEditor({
    extensions: extensoes,
    content: minuta.conteudo ?? "",
    editable: !descartada,
  });
  const salvamento = useSalvar(minuta, editor);
  const [autocompletar, setAutocompletar] = useAutocompletarLigado();
  useAutocompletar(editor, minuta.id, autocompletar && !descartada && minuta.estado === "pronta");
  const revisao = <Revisao minuta={minuta} editor={editor} historico={historico} />;
  return (
    <div className="mx-auto max-w-[1160px] space-y-3 p-4">
      <Cabecalho
        minuta={minuta}
        historico={historico}
        aoAlternar={() => {
          setHistorico(!historico);
          setAba("revisao");
        }}
        autocompletar={autocompletar}
        aoAutocompletar={setAutocompletar}
        sujo={salvamento.sujo}
      />
      <p className="border-l-2 border-atencao bg-atencao-fundo px-3 py-1.5 text-sm text-atencao">
        Confira nomes de terceiros antes de usar. Trechos marcados com [CONFERIR] precisam de
        pesquisa.
      </p>
      <div className="grid gap-4 lg:grid-cols-[1fr_360px]">
        <FolhaDaMinuta minuta={minuta} editor={editor} salvamento={salvamento} />
        <Lateral
          minuta={minuta}
          editor={editor}
          salvamento={salvamento}
          revisao={revisao}
          aba={aba}
          aoTrocar={setAba}
        />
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
  if (minuta.isLoadingError) {
    if (ehStatus(minuta.error, 404)) return <EstadoVazio titulo="Minuta não encontrada" />;
    return (
      <EstadoErro mensagem="Não deu para abrir a minuta." aoTentar={() => void minuta.refetch()} />
    );
  }
  return (
    <>
      <AvisoDeFalha consulta={minuta} />
      <MinutaAberta minuta={minuta.data} />
    </>
  );
}

function MinutaAberta({ minuta }: { minuta: Minuta }) {
  const nome = NOMES_DO_MODO[modoDe(minuta)].toLowerCase();
  if (minuta.estado === "gerando") {
    return (
      <EstadoVazio titulo={`A ${nome} está sendo gerada`}>
        <EtapaDaGeracao minuta={minuta} />
      </EstadoVazio>
    );
  }
  if (minuta.estado === "aguardando_roteiro") return <RoteiroDaMinuta minutaId={minuta.id} />;
  if (minuta.estado === "falhou") {
    return (
      <EstadoVazio titulo={`A geração desta ${nome} falhou`}>
        {minuta.motivoFalha ?? "Peça de novo pela lista de minutas do cliente."}
      </EstadoVazio>
    );
  }
  // Chat não tem documento: abre a conversa, sem editor nem exportar
  if (modoDe(minuta) === "chat") return <TelaDaConversa minuta={minuta} />;
  return <MinutaPronta minuta={minuta} />;
}

// geração Planejada: antes de escrever, a pessoa aprova o roteiro (spec 056, item 9)
function RoteiroDaMinuta({ minutaId }: { minutaId: string }) {
  return (
    <div className="mx-auto max-w-[760px] p-4">
      <TelaDoRoteiro minutaId={minutaId} />
    </div>
  );
}
