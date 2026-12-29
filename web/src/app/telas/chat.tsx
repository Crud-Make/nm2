import { getRouteApi } from "@tanstack/react-router";

import { TelaDoChat } from "@/features/chat";

const rota = getRouteApi("/autenticada/chat");

export function RotaChat() {
  const { usuario } = rota.useRouteContext();
  const { conversa } = rota.useSearch();
  // key: outra marcação com o chat já aberto troca a conversa aberta
  return <TelaDoChat key={conversa} euId={usuario.id} conversaInicial={conversa} />;
}
