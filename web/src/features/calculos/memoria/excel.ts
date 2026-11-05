import { parametros, textoDoEnquadramento, type DadosDaMemoria } from "./dados";

const real = (centavos: number) => centavos / 100;

// a planilha leva números (não texto) para o advogado conferir as somas no Excel
export async function memoriaEmExcel(d: DadosDaMemoria): Promise<Blob> {
  const XLSX = await import("xlsx");
  const ws = XLSX.utils.aoa_to_sheet(planilha(d));
  ws["!cols"] = [{ wch: 34 }, { wch: 16 }, { wch: 16 }, { wch: 14 }, { wch: 16 }, { wch: 12 }];
  const wb = XLSX.utils.book_new();
  XLSX.utils.book_append_sheet(wb, ws, "Memória de cálculo");
  const buffer: ArrayBuffer = XLSX.write(wb, { bookType: "xlsx", type: "array" });
  return new Blob([buffer], {
    type: "application/vnd.openxmlformats-officedocument.spreadsheetml.sheet",
  });
}

function planilha(d: DadosDaMemoria): (string | number)[][] {
  const r = d.resultado;
  return [
    ["MEMÓRIA DE CÁLCULO — PARCELAS EM ATRASO"],
    [d.escritorio],
    [],
    ["PARÂMETROS"],
    ...parametros(d),
    [],
    ["RESUMO"],
    ["Soma das parcelas", real(r.somaOriginalCentavos)],
    ["Correção monetária", real(r.somaCorrecaoCentavos)],
    ["Juros de mora", real(r.somaJurosCentavos)],
    ["(–) Já recebido", real(r.jaRecebidoCentavos)],
    ["TOTAL DEVIDO", real(r.totalDevidoCentavos)],
    ["Teto da RPV (60 salários mínimos)", real(r.tetoRpvCentavos)],
    ["Enquadramento", textoDoEnquadramento(r)],
    [],
    ["DEMONSTRATIVO MÊS A MÊS"],
    ["Competência", "Valor devido", "Correção", "Juros", "Atualizado", "Situação"],
    ...r.parcelas.map((p) => [
      p.descricao,
      real(p.valorOriginalCentavos),
      p.prescrita ? "" : real(p.correcaoCentavos),
      p.prescrita ? "" : real(p.jurosCentavos),
      p.prescrita ? "" : real(p.valorAtualizadoCentavos),
      p.prescrita ? "Prescrita" : "Devida",
    ]),
    [],
    ["CRITÉRIOS APLICADOS"],
    ...r.fundamentos.map((f) => [f]),
    [`Índices usados até ${r.indicesAte}`],
  ];
}
