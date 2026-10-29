import { useNavigate } from "@tanstack/react-router";

import { useSair } from "@/features/login";

// sair encerra a sessão e leva ao login; usado pelo menu do perfil e pelo fim do menu lateral
export function useSaida() {
  const navegar = useNavigate();
  const saida = useSair();
  const sair = () => saida.mutate(undefined, { onSuccess: () => void navegar({ to: "/login" }) });
  return { sair, saindo: saida.isPending };
}
