import { createRoute, useNavigate } from "@tanstack/react-router";

import { TelaDoClickNM } from "@/features/clicknm";

import { autenticada } from "./rota-autenticada";

interface RotaProps {
  listaId: string | undefined;
  tarefaId?: string;
}

// a tarefa abre no painel lateral da lista (?tarefa=<id>), spec 055-B
function RotaDoClickNM({ listaId, tarefaId }: RotaProps) {
  const navegar = useNavigate();
  const { usuario } = autenticada.useRouteContext();
  return (
    <TelaDoClickNM
      listaId={listaId}
      tarefaId={tarefaId}
      podeConfigurar={usuario.papel !== "atendente"}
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

export const rotasDoClickNM = [clicknm, listaDoClicknm] as const;
