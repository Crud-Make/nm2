// proposta do portão da spec 092: tipo "<dominio>.nivel.<ferramenta>", resumo "Descrição: {entrada em JSON}"
const SEP = ".nivel.";

const ACOES: [string, string][] = [
  ["criar_tarefa", "Criar tarefa"],
  ["registrar_pendencia", "Registrar pendência"],
  ["criar_pasta", "Criar pasta"],
  ["guardar_documento", "Guardar documento"],
  ["atualizar_cadastro", "Atualizar cadastro"],
  ["atualizar_processo", "Atualizar processo"],
  ["vincular_acervo", "Vincular acervo"],
  ["atribuir_responsavel", "Atribuir responsável"],
  ["criar_prazo", "Criar prazo"],
  ["importar_pasta", "Importar pasta"],
  ["propor_ajuste_do_manual", "Ajuste do manual"],
];

export interface AcaoDeNivel {
  acao: string;
  campos: { rotulo: string; valor: string }[];
}

export function ehDeNivel(tipo: string): boolean {
  return tipo.includes(SEP);
}

function rotuloDe(chave: string): string {
  const t = chave.replace(/([a-z])([A-Z])/g, "$1 $2").replace(/_/g, " ").toLowerCase();
  return t.charAt(0).toUpperCase() + t.slice(1);
}

function valorDe(v: unknown): string {
  if (v === null || v === undefined || v === "") return "—";
  if (typeof v === "boolean") return v ? "Sim" : "Não";
  if (Array.isArray(v)) return v.map(valorDe).join(", ");
  if (typeof v === "object")
    return Object.entries(v).map(([k, x]) => `${rotuloDe(k)}: ${valorDe(x)}`).join("; ");
  return String(v);
}

export function lerAcaoDeNivel(tipo: string, resumo: string): AcaoDeNivel {
  const nome = tipo.slice(tipo.indexOf(SEP) + SEP.length);
  const acao = ACOES.find(([p]) => nome.startsWith(p))?.[1] ?? rotuloDe(nome);
  const i = resumo.indexOf(": {");
  if (i < 0) return { acao, campos: [] };
  try {
    const entrada: unknown = JSON.parse(resumo.slice(i + 2));
    if (typeof entrada !== "object" || entrada === null || Array.isArray(entrada))
      return { acao, campos: [] };
    return {
      acao,
      campos: Object.entries(entrada).map(([k, v]) => ({ rotulo: rotuloDe(k), valor: valorDe(v) })),
    };
  } catch {
    // resumo cortado em 2000 caracteres no back: JSON incompleto, fica sem a lista
    return { acao, campos: [] };
  }
}
