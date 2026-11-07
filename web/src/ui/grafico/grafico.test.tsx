import { render, screen } from "@testing-library/react";
import { describe, expect, it } from "vitest";

import { Barras, Bateria, Linhas, Pizza, type Fatia } from ".";

const dados: Fatia[] = [
  { rotulo: "A fazer", valor: 3, cor: "#6b7280" },
  { rotulo: "Em andamento", valor: 1 },
  { rotulo: "Concluído", valor: 0 },
];

const titulos = (c: HTMLElement) => [...c.querySelectorAll("title")].map((t) => t.textContent);

describe("gráficos em SVG próprio", () => {
  it("barras: uma barra por categoria, proporcional ao maior, com <title> em cada uma", () => {
    const { container } = render(<Barras titulo="Por status" dados={dados} />);
    expect(screen.getByRole("img", { name: "Por status" })).toBeTruthy();
    expect(titulos(container)).toEqual(["A fazer: 3", "Em andamento: 1", "Concluído: 0"]);
    const barras = [...container.querySelectorAll("rect")];
    expect(barras.map((b) => b.getAttribute("width"))).toEqual(["164", `${164 / 3}`, "0"]);
    // a cor do dado vale; sem ela, a do tema
    expect(barras[0]?.getAttribute("fill")).toBe("#6b7280");
    expect(barras[1]?.getAttribute("fill")).toBe("var(--funil-2)");
  });

  it("pizza: as fatias somam a volta inteira e o total fica no meio", () => {
    const { container } = render(
      <Pizza titulo="Prioridade" dados={dados} formatar={(v) => `${v} tarefas`} />,
    );
    expect(titulos(container)).toEqual([
      "A fazer: 3 tarefas",
      "Em andamento: 1 tarefas",
      "Concluído: 0 tarefas",
    ]);
    const fatias = [...container.querySelectorAll("circle")].slice(1);
    const partes = fatias.map((f) => Number(f.getAttribute("stroke-dasharray")?.split(" ")[0]));
    expect(partes.reduce((a, b) => a + b, 0)).toBeCloseTo(2 * Math.PI * 40);
    expect(screen.getByText("4 tarefas")).toBeTruthy();
    expect(screen.getByText("75%")).toBeTruthy();
  });

  it("bateria: as partes ficam lado a lado e fecham 100", () => {
    const { container } = render(<Bateria titulo="Andamento" dados={dados} />);
    const partes = [...container.querySelectorAll("rect")].slice(1);
    expect(partes.map((p) => [p.getAttribute("x"), p.getAttribute("width")])).toEqual([
      ["0", "75"],
      ["75", "25"],
      ["100", "0"],
    ]);
    expect(titulos(container)).toHaveLength(3);
  });

  it("bateria e pizza sem nada: só o fundo, sem dividir por zero", () => {
    const zero = [{ rotulo: "A fazer", valor: 0 }];
    const { container } = render(<Bateria titulo="Vazia" dados={zero} />);
    expect(container.querySelectorAll("rect")[1]?.getAttribute("width")).toBe("0");
    render(<Pizza titulo="Vazia também" dados={zero} />);
    expect(screen.getAllByText("0%")).toHaveLength(2);
  });

  it("linhas: um ponto com <title> por x em cada série, e legenda com mais de uma", () => {
    const { container } = render(
      <Linhas
        titulo="Por semana"
        rotuloDoX={(x) => x.slice(8)}
        series={[
          {
            rotulo: "Criadas",
            pontos: [
              { x: "2026-11-02", y: 2 },
              { x: "2026-11-09", y: 4 },
            ],
          },
          {
            rotulo: "Concluídas",
            pontos: [
              { x: "2026-11-02", y: 1 },
              { x: "2026-11-09", y: 0 },
            ],
          },
        ]}
      />,
    );
    expect(titulos(container)).toEqual([
      "Criadas em 02: 2",
      "Criadas em 09: 4",
      "Concluídas em 02: 1",
      "Concluídas em 09: 0",
    ]);
    const pontos = [...container.querySelectorAll("circle")];
    // o maior encosta no topo, o zero na base
    expect(pontos[1]?.getAttribute("cy")).toBe("8");
    expect(pontos[3]?.getAttribute("cy")).toBe("122");
    expect(screen.getByText("Concluídas")).toBeTruthy();
  });
});
