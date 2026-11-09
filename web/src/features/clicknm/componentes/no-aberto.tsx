import { Button } from "@/ui/button";
import { EstadoVazio } from "@/ui/estado";

import type { Espaco, Lista } from "../api/tipos";
import type { DonoVisualizacao } from "../api/visualizacoes";
import type { Acao } from "./acoes";
import { FaixaDaSprint } from "./sprints/faixa-da-sprint";
import { PaginaDoNo, type Recorte } from "./visualizacoes/pagina-do-no";

// o que está aberto no meio da tela: um nó da árvore, Todas as tarefas ou Minhas tarefas
export type Aberto =
  | { tipo: "lista" | "espaco" | "pasta"; id: string }
  | { tipo: "tudo" }
  | { tipo: "minhas" };

interface Props {
  aberto: Aberto | undefined;
  espacos: Espaco[];
  visId: string | undefined;
  tarefaId: string | undefined;
  podeConfigurar: boolean;
  linkDe: (aberto: Aberto, visId: string) => string;
  aoAbrir: (aberto: Aberto, visId?: string) => void;
  aoTrocarVis: (visId: string | undefined) => void;
  aoAbrirTarefa: (id: string) => void;
  aoAgir: (acao: Acao) => void;
  aoEditarLayout?: (visId: string) => void;
}

interface Pagina {
  dono: DonoVisualizacao;
  titulo: string;
  recorte?: Recorte;
  lista?: Lista;
}

function paginaDe(aberto: Aberto, espacos: readonly Espaco[]): Pagina | undefined {
  if (aberto.tipo === "tudo")
    return {
      dono: { tipo: "escritorio" },
      titulo: "Todas as tarefas",
      recorte: "tudo",
    };
  if (aberto.tipo === "minhas")
    return {
      dono: { tipo: "escritorio" },
      titulo: "Minhas tarefas",
      recorte: "minhas",
    };
  const dono = { tipo: aberto.tipo, id: aberto.id };
  if (aberto.tipo === "espaco") {
    const espaco = espacos.find((e) => e.id === aberto.id);
    return espaco && { dono, titulo: espaco.nome };
  }
  const pastas = espacos.flatMap((e) => e.pastas);
  if (aberto.tipo === "pasta") {
    const pasta = pastas.find((x) => x.id === aberto.id);
    return pasta && { dono, titulo: pasta.nome };
  }
  const listas = [...espacos.flatMap((e) => e.listas), ...pastas.flatMap((x) => x.listas)];
  const lista = listas.find((l) => l.id === aberto.id);
  return lista && { dono, titulo: lista.nome, lista };
}

export function NoAberto(p: Props) {
  const { aberto } = p;
  if (aberto === undefined) {
    const nenhuma = p.espacos.every(
      (e) => e.listas.length === 0 && e.pastas.every((x) => x.listas.length === 0),
    );
    return (
      <EstadoVazio
        titulo={nenhuma ? "Nenhuma lista ainda" : "Escolha uma lista na barra ao lado"}
      />
    );
  }
  const pagina = paginaDe(aberto, p.espacos);
  if (pagina === undefined) {
    return <EstadoVazio titulo="Este lugar não existe mais ou você não tem acesso a ele" />;
  }
  return (
    <PaginaDoNo
      key={`${aberto.tipo}-${pagina.dono.id ?? ""}`}
      dono={pagina.dono}
      titulo={pagina.titulo}
      recorte={pagina.recorte}
      visId={p.visId}
      tarefaAberta={p.tarefaId}
      linkDe={(visId) => p.linkDe(aberto, visId)}
      aoTrocarVis={p.aoTrocarVis}
      aoCriarEmTodas={(visId) => p.aoAbrir({ tipo: "tudo" }, visId)}
      aoAbrirTarefa={p.aoAbrirTarefa}
      aoEditarLayout={p.aoEditarLayout}
      faixa={faixaDe(pagina.lista, p.podeConfigurar)}
      acoes={
        p.podeConfigurar && pagina.lista && <AcoesDaLista lista={pagina.lista} aoAgir={p.aoAgir} />
      }
    />
  );
}

function faixaDe(lista: Lista | undefined, podeConfigurar: boolean) {
  if (lista?.sprint === undefined || lista.pastaId === undefined) return undefined;
  return (
    <FaixaDaSprint
      pastaId={lista.pastaId}
      listaId={lista.id}
      abertas={lista.abertas}
      podeConfigurar={podeConfigurar}
    />
  );
}

function AcoesDaLista({ lista, aoAgir }: { lista: Lista; aoAgir: (acao: Acao) => void }) {
  return (
    <>
      <Button
        variante="contorno"
        className="h-8"
        onClick={() => aoAgir({ tipo: "status", no: { tipo: "lista", lista } })}
      >
        Editar status da lista
      </Button>
      <Button
        variante="contorno"
        className="h-8"
        onClick={() => aoAgir({ tipo: "campos-da-lista", lista })}
      >
        Campos
      </Button>
      <Button
        variante="contorno"
        className="h-8"
        onClick={() => aoAgir({ tipo: "formularios", lista })}
      >
        Formulários
      </Button>
    </>
  );
}
