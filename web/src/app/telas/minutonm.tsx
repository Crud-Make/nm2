import { getRouteApi } from "@tanstack/react-router";

import { PaginaDoMinutoNM } from "@/features/minutonm";

const rota = getRouteApi("/autenticada/minutonm");

export function RotaMinutoNM() {
  const { contato, origem } = rota.useSearch();
  const { usuario } = rota.useRouteContext();
  const { papel } = usuario;
  return (
    <PaginaDoMinutoNM
      contato={contato}
      origem={origem}
      admin={papel === "admin"}
      gestor={papel !== "atendente"}
    />
  );
}
