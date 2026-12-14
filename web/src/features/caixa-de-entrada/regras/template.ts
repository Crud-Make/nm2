import type { Template } from "@/api/tipos";

// o texto com os valores digitados; variável ainda vazia continua como {{n}} para a pessoa ver o que falta
export function previaDoTemplate(
  template: Template,
  valores: Record<string, string>,
): string {
  return template.texto.replace(
    /\{\{\s*(\w+)\s*\}\}/g,
    (marca, nome: string) => {
      const valor = (valores[nome] ?? "").trim();
      return valor === "" ? marca : valor;
    },
  );
}

// o formulário nasce das variáveis que o próprio template declara; nada digitado à mão
export function variaveisCompletas(
  template: Template,
  valores: Record<string, string>,
): boolean {
  return template.variaveis.every((v) => (valores[v.nome] ?? "").trim() !== "");
}

export function valoresLimpos(
  template: Template,
  valores: Record<string, string>,
) {
  return Object.fromEntries(
    template.variaveis.map((v) => [v.nome, (valores[v.nome] ?? "").trim()]),
  );
}
