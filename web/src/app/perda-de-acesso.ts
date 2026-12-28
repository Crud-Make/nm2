import type { Query } from "@tanstack/react-query";

import { ehStatus } from "@/api/erro";

// perdeu o acesso ou o item foi apagado: o conteúdo antigo sai da tela. Só a falha de internet o mantém
export function esquecerSemAcesso(erro: unknown, consulta: Query<unknown, unknown, unknown>) {
  if (ehStatus(erro, 403) || ehStatus(erro, 404)) consulta.setState({ data: undefined });
}
