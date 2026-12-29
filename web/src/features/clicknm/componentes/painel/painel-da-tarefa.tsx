import { useState, type Dispatch, type SetStateAction } from "react";

import { ehStatus } from "@/api/erro";
import { AvisoDeFalha, Carregando, EstadoErro, EstadoVazio, Esqueleto } from "@/ui/estado";

import { useArvore } from "../../api/arvore";
import { useFicha } from "../../api/ficha";
import type { TarefaCompleta } from "../../api/tipos";
import { AnexosDaTarefa } from "../anexos/anexos-da-tarefa";
import { AtividadeDaTarefa } from "../atividade/atividade-da-tarefa";
import { SecaoCampos } from "../campos/secao-campos";
import { SecaoTempo } from "../tempo/secao-tempo";
import { CabecalhoDaTarefa } from "./cabecalho-da-tarefa";
import { CamposDaTarefa } from "./campos-da-tarefa";
import { ChecklistsDaTarefa } from "./checklists-da-tarefa";
import { DescricaoEmBlocos, type RascunhoDaDescricao } from "./descricao-em-blocos";
import { LigacoesDaTarefa } from "./ligacoes-da-tarefa";
import { SubtarefasDaTarefa } from "./subtarefas-da-tarefa";

interface Props {
  tarefaId: string;
  aoAbrirTarefa: (id: string) => void;
  aoFechar: () => void;
}

type Aba = "detalhes" | "atividade";
type Rascunhos = Record<string, RascunhoDaDescricao | undefined>;

interface ComRascunhos extends Props {
  rascunhos: Rascunhos;
  aoRascunhar: Dispatch<SetStateAction<Rascunhos>>;
}

export function PainelDaTarefa(p: Props) {
  const ficha = useFicha(p.tarefaId);
  // por tarefa: trocar de aba ou abrir uma subtarefa e voltar não perde o que foi escrito
  const [rascunhos, setRascunhos] = useState<Rascunhos>({});
  return (
    <aside
      aria-label="Tarefa aberta"
      className="flex w-[480px] max-w-full shrink-0 flex-col overflow-y-auto border-l bg-card"
    >
      <Conteudo {...p} ficha={ficha} rascunhos={rascunhos} aoRascunhar={setRascunhos} />
    </aside>
  );
}

function Conteudo(p: ComRascunhos & { ficha: ReturnType<typeof useFicha> }) {
  const { ficha } = p;
  if (ficha.isPending) {
    return (
      <Carregando rotulo="Carregando a tarefa">
        <div className="flex flex-col gap-3 p-4">
          <Esqueleto className="h-7 w-3/4" />
          <Esqueleto className="h-40" />
          <Esqueleto className="h-24" />
        </div>
      </Carregando>
    );
  }
  if (ficha.isLoadingError) {
    if (ehStatus(ficha.error, 404)) {
      return <EstadoVazio titulo="Esta tarefa não existe mais ou você não tem acesso a ela" />;
    }
    return (
      <EstadoErro
        mensagem="Não foi possível carregar a tarefa."
        aoTentar={() => void ficha.refetch()}
      />
    );
  }
  const { listaId } = ficha.data;
  if (listaId === undefined) {
    return <EstadoVazio titulo="Esta tarefa não está em nenhuma lista do ClickNM" />;
  }
  return (
    <>
      <AvisoDeFalha consulta={ficha} />
      <Ficha {...p} tarefa={ficha.data} listaId={listaId} />
    </>
  );
}

interface FichaProps extends ComRascunhos {
  tarefa: TarefaCompleta;
  listaId: string;
}

// as tags são do espaço da lista da tarefa, que pode não ser a lista aberta (dependência, relação)
function useEspacoDaLista(listaId: string) {
  const arvore = useArvore();
  const espaco = arvore.data?.find((e) =>
    [...e.listas, ...e.pastas.flatMap((x) => x.listas)].some((l) => l.id === listaId),
  );
  return espaco?.id;
}

function Ficha(p: FichaProps) {
  const [aba, setAba] = useState<Aba>("detalhes");
  const { tarefa } = p;
  return (
    <>
      <CabecalhoDaTarefa tarefa={tarefa} aoAbrirTarefa={p.aoAbrirTarefa} aoFechar={p.aoFechar} />
      <div role="tablist" aria-label="Partes da tarefa" className="flex gap-1 border-b px-4">
        <BotaoDaAba aba="detalhes" atual={aba} rotulo="Detalhes" aoEscolher={setAba} />
        <BotaoDaAba aba="atividade" atual={aba} rotulo="Atividade" aoEscolher={setAba} />
      </div>
      <div role="tabpanel" className="flex flex-col gap-6 p-4">
        {aba === "atividade" ? (
          <AtividadeDaTarefa tarefaId={tarefa.id} listaId={p.listaId} />
        ) : (
          <Detalhes {...p} tarefa={tarefa} />
        )}
      </div>
    </>
  );
}

function Detalhes(p: FichaProps) {
  const { tarefa } = p;
  const espacoId = useEspacoDaLista(p.listaId);
  return (
    <>
      <CamposDaTarefa key={tarefa.atualizadaEm} tarefa={tarefa} espacoId={espacoId} />
      <SecaoCampos tarefa={tarefa} listaId={p.listaId} />
      <DescricaoEmBlocos
        key={`descricao:${tarefa.id}`}
        tarefa={tarefa}
        rascunho={p.rascunhos[tarefa.id]}
        aoMudar={(mudar) =>
          p.aoRascunhar((todos) => ({ ...todos, [tarefa.id]: mudar(todos[tarefa.id]) }))
        }
      />
      <SubtarefasDaTarefa tarefa={tarefa} listaId={p.listaId} aoAbrirTarefa={p.aoAbrirTarefa} />
      <ChecklistsDaTarefa tarefa={tarefa} />
      <SecaoTempo tarefa={tarefa} />
      <LigacoesDaTarefa tarefa={tarefa} aoAbrirTarefa={p.aoAbrirTarefa} />
      <AnexosDaTarefa tarefaId={tarefa.id} anexos={tarefa.anexos} />
    </>
  );
}

interface AbaProps {
  aba: Aba;
  atual: Aba;
  rotulo: string;
  aoEscolher: (aba: Aba) => void;
}

function BotaoDaAba({ aba, atual, rotulo, aoEscolher }: AbaProps) {
  const ativa = aba === atual;
  return (
    <button
      type="button"
      role="tab"
      aria-selected={ativa}
      onClick={() => aoEscolher(aba)}
      className={
        ativa
          ? "-mb-px h-9 border-b-2 border-canal-acento px-2 text-[13px] font-medium"
          : "h-9 px-2 text-[13px] text-texto-2 hover:text-foreground"
      }
    >
      {rotulo}
    </button>
  );
}
