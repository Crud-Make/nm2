import { createRoute, useNavigate, useParams, type AnyRoute } from "@tanstack/react-router";

import { PaginaDaAudiencia, TelaDeAudiencias } from "@/features/audiencias";

// /audiencias e /audiencias/$id (spec 033); fora do router.tsx para ele caber nas 250 linhas
export function criarRotasDeAudiencias<Pai extends AnyRoute>(pai: Pai) {
  const lista = createRoute({
    getParentRoute: () => pai,
    path: "/audiencias",
    component: function RotaAudiencias() {
      const navegar = useNavigate();
      return (
        <TelaDeAudiencias
          aoAbrir={(id) => void navegar({ to: "/audiencias/$id", params: { id } })}
        />
      );
    },
  });
  const detalhe = createRoute({
    getParentRoute: () => pai,
    path: "/audiencias/$id",
    component: function RotaAudiencia() {
      const { id = "" } = useParams({ strict: false });
      const navegar = useNavigate();
      return (
        <PaginaDaAudiencia key={id} id={id} aoVoltar={() => void navegar({ to: "/audiencias" })} />
      );
    },
  });
  return [lista, detalhe] as const;
}
