import { fireEvent, render, screen, waitFor } from "@testing-library/react";
import { useState } from "react";
import { beforeEach, describe, expect, it } from "vitest";

import { ErroDaPlanilha } from "../../api/erro-da-planilha";
import { ColunaParametros } from "./coluna-parametros";
import { separarGrupos } from "./colunas";
import { execucao, prescricao } from "./dados-de-teste-criminal";
import { catalogoDosTipos } from "./dados-de-teste-tipos";
import { trabalhista } from "./dados-de-teste-trabalhista";
import { horaDoRascunho, lerRascunho } from "./rascunho";
import { valoresIniciais, type Valores } from "./valores";

const [dosimetria = execucao] = catalogoDosTipos.itens.filter(
  (t) => t.tipo === "criminal_dosimetria",
);

type Extra = { erro?: ErroDaPlanilha | null; tentativa?: number };

// a coluna com o estado dela, como a casca monta: os valores sobem e voltam
function Coluna({ erro = null, tentativa = 0 }: Extra) {
  const [valores, setValores] = useState<Valores>(valoresIniciais(trabalhista));
  const erros = erro?.campo === undefined ? {} : { [erro.campo]: erro.message };
  return (
    <ColunaParametros
      tipo={trabalhista}
      tiposDaArea={[trabalhista]}
      aoTrocarTipo={() => {}}
      grupos={separarGrupos(trabalhista).parametros}
      valores={valores}
      erros={erros}
      tentativa={tentativa}
      aoMudar={(c, v) => setValores((vs) => ({ ...vs, [c]: v }))}
      aoRestaurar={setValores}
      aoCalcular={() => {}}
      calculando={false}
      calculavel
      erroDoServidor={erro}
      refazendo={false}
    />
  );
}

beforeEach(() => localStorage.clear());

describe("coluna Parâmetros do cálculo", () => {
  it("salva o rascunho no navegador, mostra a hora e restaura ao voltar", async () => {
    const primeira = render(<Coluna />);
    expect(
      screen.getByRole("heading", { name: "Parâmetros do cálculo — Trabalhista" }),
    ).toBeTruthy();
    fireEvent.click(screen.getByLabelText(/^Horas extras$/));
    fireEvent.change(screen.getByLabelText(/^Honorários de sucumbência/), {
      target: { value: "15" },
    });
    fireEvent.click(screen.getByRole("button", { name: "Salvar rascunho" }));

    const salvo = lerRascunho(trabalhista.tipo);
    expect(salvo?.valores.honorarios).toBe("15");
    expect(screen.getByText(`Rascunho salvo ${horaDoRascunho(salvo?.salvoEm ?? "")}`)).toBeTruthy();

    primeira.unmount();
    render(<Coluna />);
    await waitFor(() =>
      expect(screen.getByLabelText<HTMLInputElement>(/^Honorários de sucumbência/).value).toBe(
        "15",
      ),
    );
    expect(screen.getByLabelText<HTMLInputElement>(/^Horas extras$/).checked).toBe(true);
    expect(screen.getByText(/^Rascunho salvo \d\d:\d\d$/)).toBeTruthy();
  });

  it("rascunho quebrado no navegador é ignorado", () => {
    localStorage.setItem(`nm2.calculos.rascunho.${trabalhista.tipo}`, "{não é json");
    expect(lerRascunho(trabalhista.tipo)).toBeNull();
    render(<Coluna />);
    expect(screen.queryByText(/Rascunho salvo/)).toBeNull();
  });

  it("o 422 num campo de bloco fechado abre o bloco e põe o foco no campo", async () => {
    const { rerender } = render(<Coluna />);
    fireEvent.click(screen.getByRole("button", { name: /^Parâmetros de liquidação/ }));
    expect(screen.queryByLabelText(/^Honorários de sucumbência/)).toBeNull();

    const erro = new ErroDaPlanilha("Honorários acima de 20%.", "honorarios");
    rerender(<Coluna erro={erro} tentativa={1} />);
    const campo = await screen.findByLabelText(/^Honorários de sucumbência/);
    expect(screen.getByText("Honorários acima de 20%.")).toBeTruthy();
    expect(screen.getByText("falta corrigir")).toBeTruthy();
    await waitFor(() => expect(document.activeElement).toBe(campo));
  });

  it("o seletor de tipo só aparece quando a área tem mais de um", () => {
    render(
      <ColunaParametros
        tipo={execucao}
        tiposDaArea={[execucao, prescricao, dosimetria]}
        aoTrocarTipo={() => {}}
        grupos={separarGrupos(execucao).parametros}
        valores={valoresIniciais(execucao)}
        erros={{}}
        tentativa={0}
        aoMudar={() => {}}
        aoRestaurar={() => {}}
        aoCalcular={() => {}}
        calculando={false}
        calculavel
        erroDoServidor={null}
        refazendo={false}
      />,
    );
    expect(screen.getByLabelText<HTMLSelectElement>("Tipo de cálculo").value).toBe(execucao.tipo);
    const naoCalcula = screen.getByRole<HTMLOptionElement>("option", {
      name: "Dosimetria da pena — ainda não calcula pela tela",
    });
    expect(naoCalcula.disabled).toBe(true);
  });
});
