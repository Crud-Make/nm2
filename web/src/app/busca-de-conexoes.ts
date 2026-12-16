import type { CartaoAberto } from "@/features/conexoes";
import type { ResultadoDaConexao } from "@/features/agenda";

// Busca da tela de Conexões (e da volta do Google em /agenda).
export interface BuscaDeConexoes {
  conexao?: ResultadoDaConexao;
  aberto?: CartaoAberto;
  semCliente?: 1;
  movimentacao?: string;
  gmail?: "ok" | "erro";
  drive?: "ok" | "erro";
}

export function validarConexoes(busca: Record<string, unknown>): BuscaDeConexoes {
  const { conexao, aberto, semCliente, movimentacao, gmail, drive } = busca;
  const resultado = (v: unknown) => (v === "ok" || v === "erro" ? v : undefined);
  return {
    conexao: conexao === "ok" || conexao === "erro" ? conexao : undefined,
    aberto:
      aberto === "outlook" ||
      aberto === "google_agenda" ||
      aberto === "gmail" ||
      aberto === "drive" ||
      aberto === "leads" ||
      aberto === "avisar" ||
      aberto === "automacoes" ||
      aberto === "chaves"
        ? aberto
        : undefined,
    semCliente: semCliente === 1 || semCliente === "1" ? 1 : undefined,
    movimentacao:
      typeof movimentacao === "string" && movimentacao !== "" ? movimentacao : undefined,
    gmail: resultado(gmail),
    drive: resultado(drive),
  };
}
