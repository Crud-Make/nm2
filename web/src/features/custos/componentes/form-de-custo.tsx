import { useState } from "react";

import { Button } from "@/ui/button";
import { Input } from "@/ui/input";
import { Label } from "@/ui/label";
import { lerNumeroDigitado } from "@/ui/numero";

import { useCartoes, useSalvarServico, type Custo, type CustoEntrada } from "../api/custos";
import { CAMPO } from "./comum";

export const MESES = [
  "janeiro",
  "fevereiro",
  "março",
  "abril",
  "maio",
  "junho",
  "julho",
  "agosto",
  "setembro",
  "outubro",
  "novembro",
  "dezembro",
];

export function FormDeCusto({ custo, aoFechar }: { custo: Custo | null; aoFechar: () => void }) {
  const salvar = useSalvarServico();
  const cartoes = useCartoes();
  const [servico, setServico] = useState(custo?.servico ?? "");
  const [ativo, setAtivo] = useState(custo?.ativo ?? true);
  const [valor, setValor] = useState(custo?.valor?.toLocaleString("pt-BR") ?? "");
  const [moeda, setMoeda] = useState<CustoEntrada["moeda"]>(custo?.moeda ?? "BRL");
  const [ciclo, setCiclo] = useState<CustoEntrada["ciclo"]>(custo?.ciclo ?? "mensal");
  const [dia, setDia] = useState(custo?.diaCobranca?.toString() ?? "");
  const [mes, setMes] = useState(custo?.mesCobranca?.toString() ?? "");
  const [cartaoId, setCartaoId] = useState(custo?.cartaoId ?? "");
  const [observacao, setObservacao] = useState(custo?.observacao ?? "");
  const [aviso, setAviso] = useState<string | null>(null);

  function confirmar() {
    if (!servico.trim()) return setAviso("Informe o nome do serviço.");
    if (valor.trim() !== "" && lerNumeroDigitado(valor) === undefined)
      return setAviso("Quanto custa: digite um valor, como 1.500 ou 99,90.");
    const diaN = ciclo === "consumo" ? undefined : lerNumeroDigitado(dia);
    if (diaN !== undefined && (diaN < 1 || diaN > 31))
      return setAviso("Dia da cobrança entre 1 e 31.");
    salvar.mutate(
      {
        id: custo?.id,
        corpo: {
          servico: servico.trim(),
          ativo,
          valor: lerNumeroDigitado(valor),
          moeda,
          ciclo,
          diaCobranca: diaN,
          mesCobranca: ciclo === "anual" ? lerNumeroDigitado(mes) : undefined,
          cartaoId: cartaoId || undefined,
          observacao: observacao.trim() || undefined,
        },
      },
      {
        onSuccess: aoFechar,
        onError: () => setAviso("Não deu para salvar. Tente de novo."),
      },
    );
  }

  return (
    <div className="space-y-3 rounded-md border p-4">
      <div className="grid gap-3 sm:grid-cols-3">
        <div className="space-y-1 sm:col-span-3">
          <Label htmlFor="servico">Serviço</Label>
          <Input
            id="servico"
            placeholder="Ex.: Hospedagem"
            value={servico}
            onChange={(e) => setServico(e.target.value)}
          />
        </div>
        <div className="space-y-1 sm:col-span-2">
          <Label htmlFor="valor">Quanto custa</Label>
          <Input
            id="valor"
            inputMode="decimal"
            placeholder="0,00"
            value={valor}
            onChange={(e) => setValor(e.target.value)}
          />
        </div>
        <div className="space-y-1">
          <Label htmlFor="moeda">Moeda</Label>
          <select
            id="moeda"
            className={`${CAMPO} w-full`}
            value={moeda}
            onChange={(e) => setMoeda(e.target.value === "USD" ? "USD" : "BRL")}
          >
            <option value="BRL">Real (R$)</option>
            <option value="USD">Dólar (US$)</option>
          </select>
        </div>
        <div className="space-y-1">
          <Label htmlFor="ciclo">Como é cobrado</Label>
          <select
            id="ciclo"
            className={`${CAMPO} w-full`}
            value={ciclo}
            onChange={(e) =>
              setCiclo(
                e.target.value === "anual"
                  ? "anual"
                  : e.target.value === "consumo"
                    ? "consumo"
                    : "mensal",
              )
            }
          >
            <option value="mensal">Todo mês</option>
            <option value="anual">Uma vez por ano</option>
            <option value="consumo">Pelo que usar</option>
          </select>
        </div>
        {ciclo !== "consumo" && (
          <div className="space-y-1">
            <Label htmlFor="dia">Dia da cobrança</Label>
            <Input
              id="dia"
              inputMode="numeric"
              value={dia}
              onChange={(e) => setDia(e.target.value)}
            />
          </div>
        )}
        {ciclo === "anual" && (
          <div className="space-y-1">
            <Label htmlFor="mes">Mês</Label>
            <select
              id="mes"
              className={`${CAMPO} w-full`}
              value={mes}
              onChange={(e) => setMes(e.target.value)}
            >
              <option value="">Escolher</option>
              {MESES.map((m, i) => (
                <option key={m} value={i + 1}>
                  {m}
                </option>
              ))}
            </select>
          </div>
        )}
      </div>
      <div className="space-y-1">
        <Label htmlFor="cartao">Cartão que paga</Label>
        <select
          id="cartao"
          className={`${CAMPO} w-full`}
          value={cartaoId}
          onChange={(e) => setCartaoId(e.target.value)}
        >
          <option value="">Não informado</option>
          {cartoes.data?.map((c) => (
            <option key={c.id} value={c.id}>
              {c.apelido}
            </option>
          ))}
        </select>
      </div>
      <div className="space-y-1">
        <Label htmlFor="obs-custo">Observação</Label>
        <Input
          id="obs-custo"
          placeholder="Plano contratado, quem contratou…"
          value={observacao}
          onChange={(e) => setObservacao(e.target.value)}
        />
      </div>
      <label className="flex items-center gap-2 text-sm">
        <input type="checkbox" checked={ativo} onChange={(e) => setAtivo(e.target.checked)} />
        Estou usando este serviço (desmarcado, não entra na conta)
      </label>
      {aviso && (
        <p role="alert" className="text-sm text-destructive">
          {aviso}
        </p>
      )}
      <div className="flex justify-end gap-2">
        <Button variante="fantasma" onClick={aoFechar}>
          Cancelar
        </Button>
        <Button onClick={confirmar} disabled={salvar.isPending}>
          {salvar.isPending ? "Salvando…" : "Salvar"}
        </Button>
      </div>
    </div>
  );
}
