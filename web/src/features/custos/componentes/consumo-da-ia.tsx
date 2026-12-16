import { useState } from "react";

import { Barras } from "@/ui/grafico";
import { Input } from "@/ui/input";
import { Label } from "@/ui/label";

import { useConsumoDaIA } from "../api/custos";
import { dolarDeCentavos, EstadoDaConsulta, EstadoVazio } from "./comum";

const NOME_DA_FUNCAO: Record<string, string> = {
  atendimento: "Atendimento",
  ia_juridica: "Assistente jurídico",
  bi: "BI",
  reuniao_venda: "Reunião de venda",
  resumo_do_dia: "Resumo do dia",
  resumo_painel: "Resumo do painel",
  busca: "Busca",
  comprovantes: "Leitura de comprovantes",
  ligacao: "Ligações",
  parecer: "Parecer",
  fundamentacao: "Fundamentação",
  recrutamento: "Recrutamento",
  calculo: "Cálculos",
  ia_processo: "Análise de processo",
  transcricao: "Transcrição de áudio",
  agente_interno: "Agente interno",
  voz_ao_vivo: "Voz ao vivo",
  voz: "Voz falada",
  memoria_caco: "Memória do Caco",
  resumo_voz: "Resumo da ligação",
  embedding: "Busca na base",
  minutas: "Minutas",
  outros: "Antes do detalhamento",
};

function mesAtual() {
  return new Date()
    .toLocaleDateString("sv-SE", { timeZone: "America/Sao_Paulo" })
    .slice(0, 7);
}

export function ConsumoDaIA() {
  const [mes, setMes] = useState(mesAtual);
  const consumo = useConsumoDaIA(mes);
  const dados = consumo.data;

  const porDia = new Map<string, number>();
  for (const d of dados?.porDia ?? [])
    porDia.set(d.dia, (porDia.get(d.dia) ?? 0) + d.centavos);

  return (
    <div className="space-y-4">
      <div className="flex items-end gap-3">
        <div className="space-y-1">
          <Label htmlFor="mes-consumo">Mês</Label>
          <Input
            id="mes-consumo"
            type="month"
            value={mes}
            onChange={(e) => e.target.value && setMes(e.target.value)}
            className="h-9 w-40"
          />
        </div>
        {dados && (
          <p className="ml-auto text-right">
            <span className="block text-xs text-muted-foreground">
              Gasto no mês
            </span>
            <span className="text-lg font-semibold tabular-nums">
              {dolarDeCentavos(dados.totalCentavos)}
            </span>
          </p>
        )}
      </div>
      <EstadoDaConsulta consulta={consumo} oQue="o consumo da IA" />
      {dados &&
        (dados.porFuncao.length === 0 ? (
          <EstadoVazio titulo="Nenhum gasto de IA neste mês" />
        ) : (
          <>
            <section className="space-y-2">
              <h3 className="text-sm font-semibold">Por função</h3>
              <Barras
                titulo="Gasto da IA por função"
                formatar={dolarDeCentavos}
                dados={[...dados.porFuncao]
                  .sort((a, b) => b.centavos - a.centavos)
                  .map((f) => ({
                    rotulo: NOME_DA_FUNCAO[f.funcao] ?? f.funcao,
                    valor: f.centavos,
                  }))}
              />
            </section>
            <section className="space-y-2">
              <h3 className="text-sm font-semibold">Por dia</h3>
              <Barras
                titulo="Gasto da IA por dia"
                formatar={dolarDeCentavos}
                dados={[...porDia].map(([dia, valor]) => ({
                  rotulo: `${dia.slice(8, 10)}/${dia.slice(5, 7)}`,
                  valor,
                }))}
              />
            </section>
          </>
        ))}
    </div>
  );
}
