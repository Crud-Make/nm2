import { fireEvent, screen, within } from "@testing-library/react";
import { http, HttpResponse } from "msw";

// a prévia da coluna 3 busca o PDF gravado assim que há cálculo; nos testes não é um PDF de verdade
export const pdfDeTeste = http.get("*/v1/calculos/:id/arquivo", () => new HttpResponse("x"));

// as tabelas, os critérios e os avisos por extenso ficam em "Ver memória completa"
export async function abrirMemoria() {
  fireEvent.click(await screen.findByRole("button", { name: "Ver memória completa" }));
  return within(screen.getByRole("dialog", { name: "Memória completa do cálculo" }));
}
