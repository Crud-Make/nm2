import { useNavigate } from "@tanstack/react-router";

import { MinutasDoCliente } from "./componentes/minutas-do-cliente";
import { TelaDoMinutoNM } from "./componentes/tela-do-minutonm";

// Sem contato, a tela do escritório; com contato, as minutas dele. Abrir leva ao editor (/minutas/$minutaId).
export function PaginaDoMinutoNM({ contato, admin }: { contato?: string; admin: boolean }) {
  const navegar = useNavigate();
  const aoAbrir = (minutaId: string) => void navegar({ href: `/minutas/${minutaId}` });
  return contato === undefined ? (
    <TelaDoMinutoNM admin={admin} aoAbrir={aoAbrir} />
  ) : (
    <MinutasDoCliente contatoId={contato} aoAbrir={aoAbrir} />
  );
}
