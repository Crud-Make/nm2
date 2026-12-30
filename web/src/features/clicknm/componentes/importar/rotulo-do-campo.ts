import type { Conflito } from "../../api/importacoes";

export const ROTULO_DO_CAMPO: Record<Conflito["campos"][number]["campo"], string> = {
  titulo: "Título",
  descricao: "Descrição",
  status: "Status",
  prioridade: "Prioridade",
  responsaveis: "Responsáveis",
  observadores: "Observadores",
  prazo: "Prazo",
  inicio: "Início",
  estimativa: "Estimativa",
  pontos: "Pontos",
  tipo: "Tipo",
  lista: "Lista",
  pai: "Tarefa principal",
  tags: "Tags",
  checklists: "Checklists",
  camposPersonalizados: "Campos personalizados",
  concluidaEm: "Concluída em",
  arquivada: "Arquivada",
};
