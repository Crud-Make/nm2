import { getRouteApi, useNavigate } from "@tanstack/react-router";

import { TelaDoClickNM, type Aberto } from "@/features/clicknm";

import { useIrPara, type Busca, type BuscaDaFolha } from "../../ir-ao-no";

const autenticada = getRouteApi("/autenticada");
const folhaDoClicknm = getRouteApi("/autenticada/clicknm/folha");
const listaDoClicknm = getRouteApi("/autenticada/clicknm/listas/$listaId");
const espacoDoClicknm = getRouteApi("/autenticada/clicknm/espacos/$id");
const pastaDoClicknm = getRouteApi("/autenticada/clicknm/pastas/$id");
const tudoDoClicknm = getRouteApi("/autenticada/clicknm/tudo");
const minhasDoClicknm = getRouteApi("/autenticada/clicknm/minhas");

const CAMINHO = { lista: "listas", espaco: "espacos", pasta: "pastas" } as const;

function caminhoDe(aberto: Aberto) {
  return "id" in aberto
    ? `/clicknm/${CAMINHO[aberto.tipo]}/${aberto.id}`
    : `/clicknm/${aberto.tipo}`;
}

interface RotaProps {
  aberto: Aberto | undefined;
  busca: Busca;
  importando?: boolean;
  // a rota /clicknm/folha passa a busca dela; as outras, nada
  folha?: BuscaDaFolha;
  metas?: boolean;
}

// a tarefa da faixa do cronômetro ou da folha abre no painel do nó aberto; sem nó, pela rota da tarefa
function useIrParaTarefa(aberto: Aberto | undefined, busca: Busca) {
  const irPara = useIrPara();
  const navegar = useNavigate();
  return (id: string) => {
    if (aberto !== undefined) return irPara(aberto, { ...busca, tarefa: id });
    void navegar({ to: "/clicknm/tarefas/$tarefaId", params: { tarefaId: id } });
  };
}

function useFolha(filtro: BuscaDaFolha | undefined) {
  const navegar = useNavigate();
  return {
    aberta: filtro !== undefined,
    filtro: filtro ?? {},
    aoAbrir: () => void navegar({ to: "/clicknm/folha" }),
    aoMudar: (search: BuscaDaFolha) => void navegar({ to: "/clicknm/folha", search }),
  };
}

function RotaDoClickNM({ aberto, busca, importando = false, folha, metas = false }: RotaProps) {
  const irPara = useIrPara();
  const navegar = useNavigate();
  const { usuario } = autenticada.useRouteContext();
  const irParaTarefa = useIrParaTarefa(aberto, busca);
  const daFolha = useFolha(folha);
  return (
    <TelaDoClickNM
      aberto={aberto}
      visId={busca.vis}
      tarefaId={busca.tarefa}
      podeConfigurar={usuario.papel !== "atendente"}
      importacao={{
        aberta: importando,
        aoAbrir: () => void navegar({ to: "/clicknm/importar" }),
        aoFechar: () => void navegar({ to: "/clicknm" }),
      }}
      folha={daFolha}
      metas={{ aberta: metas, aoAbrir: () => void navegar({ to: "/clicknm/metas" }) }}
      aoIrParaTarefa={irParaTarefa}
      aoEditarLayout={(visId) =>
        void navegar({ to: "/clicknm/paineis/$visId/layout", params: { visId } })
      }
      aoAbrirAutomacoes={
        usuario.papel === "admin"
          ? () => void navegar({ to: "/automacoes", search: { alvo: "tarefa" } })
          : undefined
      }
      linkDe={(no, vis) => `${window.location.origin}${caminhoDe(no)}?vis=${vis}`}
      aoAbrir={(no, vis) => irPara(no, vis === undefined ? {} : { vis })}
      aoTrocarVis={(vis) =>
        aberto !== undefined && irPara(aberto, vis === undefined ? {} : { vis })
      }
      aoAbrirTarefa={(id) =>
        aberto !== undefined &&
        irPara(aberto, id === undefined ? { vis: busca.vis } : { ...busca, tarefa: id })
      }
    />
  );
}

// a tela é uma só; cada rota tem a própria função para trocar de rota remontar e trocar de nó não
export function RotaInicial() {
  return <RotaDoClickNM aberto={undefined} busca={{}} />;
}

export function RotaDeImportar() {
  return <RotaDoClickNM aberto={undefined} busca={{}} importando />;
}

export function RotaDaFolha() {
  return <RotaDoClickNM aberto={undefined} busca={{}} folha={folhaDoClicknm.useSearch()} />;
}

export function RotaDasMetas() {
  return <RotaDoClickNM aberto={undefined} busca={{}} metas />;
}

export function RotaDaLista() {
  const { listaId } = listaDoClicknm.useParams();
  return (
    <RotaDoClickNM aberto={{ tipo: "lista", id: listaId }} busca={listaDoClicknm.useSearch()} />
  );
}

export function RotaDoEspaco() {
  const { id } = espacoDoClicknm.useParams();
  return <RotaDoClickNM aberto={{ tipo: "espaco", id }} busca={espacoDoClicknm.useSearch()} />;
}

export function RotaDaPasta() {
  const { id } = pastaDoClicknm.useParams();
  return <RotaDoClickNM aberto={{ tipo: "pasta", id }} busca={pastaDoClicknm.useSearch()} />;
}

export function RotaDeTudo() {
  return <RotaDoClickNM aberto={{ tipo: "tudo" }} busca={tudoDoClicknm.useSearch()} />;
}

export function RotaDasMinhas() {
  return <RotaDoClickNM aberto={{ tipo: "minhas" }} busca={minhasDoClicknm.useSearch()} />;
}
