export function rotuloDoTipo(r: {
  tipo: "administrativo" | "judicial";
  tipoPagamento?: "rpv" | "precatorio";
}): string {
  if (r.tipo === "administrativo") return "Administrativo";
  return r.tipoPagamento === "rpv" ? "RPV" : "Precatório";
}

export function referencia(r: {
  tipo: "administrativo" | "judicial";
  numeroBeneficio?: string;
  numeroProcesso?: string;
}): string {
  const texto =
    r.tipo === "administrativo" ? r.numeroBeneficio : r.numeroProcesso;
  return texto === undefined || texto === "" ? "—" : texto;
}
