import { useCallback } from "react";

import { createRoute, useNavigate } from "@tanstack/react-router";

import { AbrirTarefa, TelaDoClickNM } from "@/features/clicknm";

import { autenticada } from "./rota-autenticada";

interface RotaProps {
  listaId: string | undefined;
  tarefaId?: string;
  importando?: boolean;
}

// a tarefa abre no painel lateral da lista (?tarefa=<id>), spec 055-B
function RotaDoClickNM({ listaId, tarefaId, importando = false }: RotaProps) {
  const navegar = useNavigate();
  const { usuario } = autenticada.useRouteContext();
  return (
    <TelaDoClickNM
      listaId={listaId}
      tarefaId={tarefaId}
      podeConfigurar={usuario.papel !== "atendente"}
      importacao={{
        aberta: importando,
        aoAbrir: () => void navegar({ to: "/clicknm/importar" }),
        aoFechar: () => void navegar({ to: "/clicknm" }),
      }}
      aoAbrirLista={(id) =>
        void navegar({ to: "/clicknm/listas/$listaId", params: { listaId: id } })
      }
      aoAbrirTarefa={(id) =>
        listaId !== undefined &&
        void navegar({
          to: "/clicknm/listas/$listaId",
          params: { listaId },
          search: id === undefined ? {} : { tarefa: id },
        })
      }
    />
  );
}

const clicknm = createRoute({
  getParentRoute: () => autenticada,
  path: "/clicknm",
  component: () => <RotaDoClickNM listaId={undefined} />,
});

// a tela Importar do ClickUp (055-K) e o link do aviso importacao_falhou; só para quem pode configurar
const importarDoClicknm = createRoute({
  getParentRoute: () => autenticada,
  path: "/clicknm/importar",
  component: () => <RotaDoClickNM listaId={undefined} importando />,
});

const listaDoClicknm = createRoute({
  getParentRoute: () => autenticada,
  path: "/clicknm/listas/$listaId",
  validateSearch: (busca: Record<string, unknown>): { tarefa?: string } =>
    typeof busca.tarefa === "string" ? { tarefa: busca.tarefa } : {},
  component: function RotaDaLista() {
    const { listaId } = listaDoClicknm.useParams();
    const { tarefa } = listaDoClicknm.useSearch();
    return <RotaDoClickNM listaId={listaId} tarefaId={tarefa} />;
  },
});

// o link dos avisos de comentário: /clicknm/tarefas/<id> vira a lista da tarefa com o painel aberto
const tarefaDoClicknm = createRoute({
  getParentRoute: () => autenticada,
  path: "/clicknm/tarefas/$tarefaId",
  component: function RotaDaTarefa() {
    const { tarefaId } = tarefaDoClicknm.useParams();
    const navegar = useNavigate();
    const aoAchar = useCallback(
      (listaId: string, id: string) =>
        void navegar({
          to: "/clicknm/listas/$listaId",
          params: { listaId },
          search: { tarefa: id },
          replace: true,
        }),
      [navegar],
    );
    return <AbrirTarefa tarefaId={tarefaId} aoAchar={aoAchar} />;
  },
});

export const rotasDoClickNM = [
  clicknm,
  importarDoClicknm,
  listaDoClicknm,
  tarefaDoClicknm,
] as const;
