import { createRoute, useNavigate } from "@tanstack/react-router";

import { TelaDoClickNM } from "@/features/clicknm";

import { autenticada } from "./rota-autenticada";

// abrir a tarefa reaproveita a tela de Tarefas (?aberto=<id>), sem importar a feature
function RotaDoClickNM({ listaId }: { listaId: string | undefined }) {
  const navegar = useNavigate();
  const { usuario } = autenticada.useRouteContext();
  return (
    <TelaDoClickNM
      listaId={listaId}
      podeConfigurar={usuario.papel !== "atendente"}
      aoAbrirLista={(id) =>
        void navegar({ to: "/clicknm/listas/$listaId", params: { listaId: id } })
      }
      aoAbrirTarefa={(id) => void navegar({ to: "/tarefas", search: { aberto: id } })}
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
  component: function RotaDaLista() {
    const { listaId } = listaDoClicknm.useParams();
    return <RotaDoClickNM listaId={listaId} />;
  },
});

export const rotasDoClickNM = [clicknm, listaDoClicknm] as const;
