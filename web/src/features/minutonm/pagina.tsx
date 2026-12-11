import { useNavigate } from "@tanstack/react-router";

import { MinutasDoCliente } from "./componentes/minutas-do-cliente";
import { TelaDoMinutoNM } from "./componentes/tela-do-minutonm";

interface Props {
  contato?: string;
  // "Gerar minuta com esta conversa/análise" abre o pedido do cliente com a origem
  origem?: string;
  admin: boolean;
  gestor: boolean;
}

// Sem contato, a tela do escritório; com contato, as minutas dele. Abrir leva ao editor (/minutas/$minutaId).
export function PaginaDoMinutoNM({ contato, origem, admin, gestor }: Props) {
  const navegar = useNavigate();
  const aoAbrir = (minutaId: string) =>
    void navegar({ href: `/minutas/${minutaId}` });
  return contato === undefined ? (
    <TelaDoMinutoNM admin={admin} gestor={gestor} aoAbrir={aoAbrir} />
  ) : (
    <MinutasDoCliente contatoId={contato} origemId={origem} aoAbrir={aoAbrir} />
  );
}
