// proposta do portão da spec 092: tipo "<dominio>.nivel.<ferramenta>", resumo "Descrição: campo: valor; campo: valor"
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

export function lerAcaoDeNivel(tipo: string, resumo: string): AcaoDeNivel {
  const nome = tipo.slice(tipo.indexOf(SEP) + SEP.length);
  const acao = ACOES.find(([p]) => nome.startsWith(p))?.[1] ?? rotuloDe(nome);
  // resumo "Descrição: campo: valor; campo: valor", cortado com "…" se passou de 2000 no back
  const i = resumo.indexOf(": ");
  if (i < 0) return { acao, campos: [] };
  const campos = resumo
    .slice(i + 2)
    .split("; ")
    .flatMap((par) => {
      const j = par.indexOf(": ");
      return j < 0 ? [] : [{ rotulo: rotuloDe(par.slice(0, j)), valor: par.slice(j + 2) || "—" }];
    });
  return { acao, campos };
}
