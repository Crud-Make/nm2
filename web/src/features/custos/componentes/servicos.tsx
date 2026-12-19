import { useState } from "react";

import { Button } from "@/ui/button";

import { useApagarServico, useServicos, type Custo } from "../api/custos";
import { dinheiro, EstadoDaConsulta, EstadoVazio } from "./comum";
import { FormDeCusto, MESES } from "./form-de-custo";

const CICLO = {
  mensal: "por mês",
  anual: "por ano",
  consumo: "por mês, pelo uso",
} as const;

// peso mensal: anual divide por 12; consumo é a média que a pessoa informou
function porMes(lista: Custo[], moeda: "BRL" | "USD") {
  return lista
    .filter((c) => c.ativo && c.moeda === moeda && c.valor !== undefined)
    .reduce(
      (soma, c) => soma + (c.valor ?? 0) / (c.ciclo === "anual" ? 12 : 1),
      0,
    );
}

function quando(c: Custo) {
  if (c.ciclo === "consumo") return "sem data fixa";
  if (!c.diaCobranca) return "dia não informado";
  if (c.ciclo === "anual" && c.mesCobranca)
    return `dia ${c.diaCobranca} de ${MESES[c.mesCobranca - 1]}`;
  return `todo dia ${c.diaCobranca}`;
}

export function Servicos() {
  const servicos = useServicos();
  const apagar = useApagarServico();
  const [emEdicao, setEmEdicao] = useState<Custo | "novo" | null>(null);
  const lista = servicos.data ?? [];
  const semValor = lista.filter((c) => c.ativo && c.valor === undefined).length;

  return (
    <div className="space-y-4">
      <div className="flex items-start gap-6">
        <p>
          <span className="block text-xs text-muted-foreground">Por mês</span>
          <span className="text-lg font-semibold tabular-nums">
            {dinheiro(porMes(lista, "BRL"))}
          </span>
          {porMes(lista, "USD") > 0 && (
            <span className="ml-2 text-sm tabular-nums text-muted-foreground">
              + {dinheiro(porMes(lista, "USD"), "USD")}
            </span>
          )}
        </p>
        <Button
          className="ml-auto shrink-0"
          onClick={() => setEmEdicao("novo")}
        >
          Novo custo
        </Button>
      </div>
      {semValor > 0 && (
        <p className="text-sm text-muted-foreground">
          {semValor === 1
            ? "1 serviço em uso está"
            : `${semValor} serviços em uso estão`}{" "}
          sem valor informado; o total acima está incompleto.
        </p>
      )}
      {emEdicao && (
        <FormDeCusto
          key={emEdicao === "novo" ? "novo" : emEdicao.id}
          custo={emEdicao === "novo" ? null : emEdicao}
          aoFechar={() => setEmEdicao(null)}
        />
      )}
      <EstadoDaConsulta consulta={servicos} oQue="os custos" />
      {servicos.data?.length === 0 && (
        <EstadoVazio titulo="Nenhum custo registrado">
          Registre os serviços que mantêm a plataforma no ar e quanto cada um
          custa.
        </EstadoVazio>
      )}
      {lista.length > 0 && (
        <ul className="divide-y rounded-md border">
          {lista.map((c) => (
            <li key={c.id} className="flex items-center gap-3 p-3 text-sm">
              <div className="min-w-0 flex-1">
                <p className="font-medium">
                  {c.servico}
                  {!c.ativo && (
                    <span className="ml-2 text-xs text-muted-foreground">
                      não utilizado
                    </span>
                  )}
                </p>
                <p className="text-xs text-muted-foreground">
                  {quando(c)} · {c.cartaoApelido ?? "cartão não informado"}
                </p>
              </div>
              <p className="tabular-nums">
                {c.valor === undefined
                  ? "sem valor"
                  : `${dinheiro(c.valor, c.moeda)} ${CICLO[c.ciclo]}`}
              </p>
              <Button variante="fantasma" onClick={() => setEmEdicao(c)}>
                Editar
              </Button>
              <Button
                variante="fantasma"
                className="text-destructive"
                disabled={apagar.isPending}
                onClick={() => {
                  if (window.confirm(`Remover ${c.servico}?`))
                    apagar.mutate(c.id);
                }}
              >
                Remover
              </Button>
            </li>
          ))}
        </ul>
      )}
    </div>
  );
}
