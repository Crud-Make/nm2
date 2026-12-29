import { createRoute, lazyRouteComponent } from "@tanstack/react-router";

import { lerBusca, lerBuscaDaFolha } from "./ir-ao-no";
import { autenticada } from "./rota-autenticada";
import { rotasDePaineis } from "./rotas-de-paineis";

const clicknm = createRoute({
  getParentRoute: () => autenticada,
  path: "/clicknm",
  component: lazyRouteComponent(() => import("./telas/clicknm"), "RotaInicial"),
});

// a tela Importar do ClickUp (055-K) e o link do aviso importacao_falhou; só para quem pode configurar
const importarDoClicknm = createRoute({
  getParentRoute: () => autenticada,
  path: "/clicknm/importar",
  component: lazyRouteComponent(() => import("./telas/clicknm"), "RotaDeImportar"),
});

const folhaDoClicknm = createRoute({
  getParentRoute: () => autenticada,
  path: "/clicknm/folha",
  validateSearch: lerBuscaDaFolha,
  component: lazyRouteComponent(() => import("./telas/clicknm"), "RotaDaFolha"),
});

// as Metas do ClickNM (055-H)
const metasDoClicknm = createRoute({
  getParentRoute: () => autenticada,
  path: "/clicknm/metas",
  component: lazyRouteComponent(() => import("./telas/clicknm"), "RotaDasMetas"),
});

const listaDoClicknm = createRoute({
  getParentRoute: () => autenticada,
  path: "/clicknm/listas/$listaId",
  validateSearch: lerBusca,
  component: lazyRouteComponent(() => import("./telas/clicknm"), "RotaDaLista"),
});

const espacoDoClicknm = createRoute({
  getParentRoute: () => autenticada,
  path: "/clicknm/espacos/$id",
  validateSearch: lerBusca,
  component: lazyRouteComponent(() => import("./telas/clicknm"), "RotaDoEspaco"),
});

const pastaDoClicknm = createRoute({
  getParentRoute: () => autenticada,
  path: "/clicknm/pastas/$id",
  validateSearch: lerBusca,
  component: lazyRouteComponent(() => import("./telas/clicknm"), "RotaDaPasta"),
});

const tudoDoClicknm = createRoute({
  getParentRoute: () => autenticada,
  path: "/clicknm/tudo",
  validateSearch: lerBusca,
  component: lazyRouteComponent(() => import("./telas/clicknm"), "RotaDeTudo"),
});

const minhasDoClicknm = createRoute({
  getParentRoute: () => autenticada,
  path: "/clicknm/minhas",
  validateSearch: lerBusca,
  component: lazyRouteComponent(() => import("./telas/clicknm"), "RotaDasMinhas"),
});

// o link dos avisos de comentário: /clicknm/tarefas/<id> vira a lista da tarefa com o painel aberto
const tarefaDoClicknm = createRoute({
  getParentRoute: () => autenticada,
  path: "/clicknm/tarefas/$tarefaId",
  component: lazyRouteComponent(() => import("./telas/tarefa-do-clicknm"), "RotaDaTarefa"),
});

export const rotasDoClickNM = [
  clicknm,
  importarDoClicknm,
  folhaDoClicknm,
  metasDoClicknm,
  listaDoClicknm,
  espacoDoClicknm,
  pastaDoClicknm,
  tudoDoClicknm,
  minhasDoClicknm,
  tarefaDoClicknm,
  ...rotasDePaineis,
] as const;
