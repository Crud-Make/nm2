import { ehStatus } from "@/api/erro";

import type { PrioridadeDoInforme } from "../../api/informes";

// mesma ordem do servidor: a mais urgente primeiro (spec 095)
export const PRIORIDADES: { valor: PrioridadeDoInforme; rotulo: string }[] = [
  { valor: "extremamente_urgente", rotulo: "Extremamente urgente" },
  { valor: "urgente", rotulo: "Urgente" },
  { valor: "normal", rotulo: "Normal" },
  { valor: "pode_esperar", rotulo: "Pode esperar" },
];

export const LIMITE = 500;

export function rotuloDa(prioridade: PrioridadeDoInforme): string {
  return PRIORIDADES.find((p) => p.valor === prioridade)?.rotulo ?? "Normal";
}

// a cor vem do data-prioridade no CSS; o texto vai sempre junto (nunca só cor)
export function Etiqueta({ prioridade }: { prioridade: PrioridadeDoInforme }) {
  return (
    <span data-prioridade={prioridade} className="quadro-etiqueta">
      <span aria-hidden className="quadro-etiqueta-ponto" />
      {rotuloDa(prioridade)}
    </span>
  );
}

export function erroDoEnvio(erro: unknown): string {
  if (ehStatus(erro, 422)) return "O informe precisa ter de 1 a 500 caracteres.";
  if (ehStatus(erro, 403)) return "Só o admin escreve e altera informes.";
  if (ehStatus(erro, 404)) return "Este informe já foi encerrado.";
  return "Não foi possível salvar o informe. Tente de novo.";
}
