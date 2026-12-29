import { useState, type FormEvent } from "react";

import type { components } from "@/api/esquema";
import { Button } from "@/ui/button";
import { Carregando, EstadoErro, EstadoVazio, Esqueleto } from "@/ui/estado";
import { Barras } from "@/ui/grafico";
import { Input } from "@/ui/input";
import { Label } from "@/ui/label";
import { lerNumeroDigitado } from "@/ui/numero";

import { useDefinirTeto, useGastosDoMes } from "./api";
import { LimiteDeVoz } from "./limite-de-voz";

type Consumo = components["schemas"]["ConsumoDaIA"];

// o gasto é gravado em dólar (preço dos provedores); sem câmbio no sistema, mostra em US$
const dolar = (centavos: number) =>
  (centavos / 100).toLocaleString("pt-BR", { style: "currency", currency: "USD" });

const AREA: Record<string, string> = {
  atendimento: "Atendimento",
  agente_interno: "Caco",
  ligacao: "Voz e ligações",
  transcricao: "Transcrição de áudio",
  comprovantes: "Documentos e comprovantes",
  ia_juridica: "Assistente jurídico",
  ia_processo: "Análise de processo",
  bi: "BI",
  busca: "Busca",
  reuniao_venda: "Reunião de venda",
  voz_ao_vivo: "Voz ao vivo",
  voz: "Voz falada",
  memoria_caco: "Memória do Caco",
  resumo_voz: "Resumo da ligação",
  embedding: "Busca na base",
  minutas: "Minutas",
  outros: "Antes do detalhamento",
};

const AUDIO = new Set(["voz", "voz_ao_vivo", "transcricao"]);

export function TelaDeGastosDaIA({ admin }: { admin: boolean }) {
  const consulta = useGastosDoMes();
  if (!admin) return <EstadoVazio titulo="Só o administrador vê os gastos da IA" />;
  return (
    <div className="max-w-6xl space-y-3 px-4 py-3">
      <h1 className="text-xl font-semibold">Gastos da IA</h1>
      {consulta.isPending && (
        <Carregando rotulo="Lendo os gastos do mês">
          <Esqueleto className="h-24 w-full" />
        </Carregando>
      )}
      {consulta.isError && (
        <EstadoErro
          mensagem="Não deu para ler os gastos da IA."
          aoTentar={() => void consulta.refetch()}
        />
      )}
      {consulta.data && <Conteudo c={consulta.data} />}
      {consulta.data && <LimiteDeVoz />}
    </div>
  );
}

function Conteudo({ c }: { c: Consumo }) {
  const pct = c.tetoCentavos > 0 ? (c.totalCentavos / c.tetoCentavos) * 100 : 0;
  const texto = `${Math.round(pct)}%`;
  const audio = c.porFuncao.reduce((s, f) => (AUDIO.has(f.funcao) ? s + f.centavos : s), 0);
  return (
    <>
      <Resumo c={c} pct={pct} texto={texto} audio={audio} />
      <FormDoTeto c={c} />
      {c.totalCentavos === 0 ? (
        <EstadoVazio titulo="Nenhum gasto de IA neste mês" />
      ) : (
        <Graficos c={c} />
      )}
    </>
  );
}

function Resumo({
  c,
  pct,
  texto,
  audio,
}: {
  c: Consumo;
  pct: number;
  texto: string;
  audio: number;
}) {
  return (
    <section className="space-y-1.5">
      {pct >= 80 && (
        <p
          role="alert"
          className="rounded-md border border-destructive/40 bg-destructive/10 px-3 py-1.5 text-[13px]"
        >
          {pct >= 100
            ? "O teto do mês acabou: a IA para e as conversas passam à equipe."
            : `O gasto já passou de 80% do teto (${texto}).`}
        </p>
      )}
      <p id="gasto-do-mes" className="text-sm">
        Gasto no mês:{" "}
        <span className="text-lg font-semibold tabular-nums">{dolar(c.totalCentavos)}</span>
        {c.tetoCentavos > 0 ? ` de ${dolar(c.tetoCentavos)} (${texto})` : " · sem teto"}
      </p>
      <p className="text-sm text-muted-foreground">
        Áudio (voz ao vivo, voz falada e transcrição):{" "}
        <span className="font-semibold text-foreground tabular-nums">{dolar(audio)}</span>
      </p>
      {c.tetoCentavos > 0 && (
        <div
          role="meter"
          aria-labelledby="gasto-do-mes"
          aria-valuemin={0}
          aria-valuemax={100}
          aria-valuenow={Math.min(pct, 100)}
          aria-valuetext={texto}
          className="h-2 overflow-hidden rounded-full bg-muted"
        >
          <div
            className={pct >= 80 ? "h-full bg-destructive" : "h-full bg-primary"}
            style={{ width: `${Math.min(pct, 100)}%` }}
          />
        </div>
      )}
    </section>
  );
}

// por dia ao lado de por área em tela larga
function Graficos({ c }: { c: Consumo }) {
  return (
    <div className="grid gap-3 lg:grid-cols-2">
      <section className="min-w-0 space-y-2 rounded-md border p-3">
        <h2 className="text-sm font-semibold">Por dia</h2>
        <PorDia c={c} />
      </section>
      <section className="min-w-0 space-y-2 rounded-md border p-3">
        <h2 className="text-sm font-semibold">Por área</h2>
        <Barras
          titulo="Gasto da IA por área"
          formatar={dolar}
          dados={c.porFuncao.map((f) => ({
            rotulo: AREA[f.funcao] ?? f.funcao,
            valor: f.centavos,
          }))}
        />
      </section>
    </div>
  );
}

function FormDoTeto({ c }: { c: Consumo }) {
  const definir = useDefinirTeto();
  const [valor, setValor] = useState((c.tetoCentavos / 100).toLocaleString("pt-BR"));
  const n = lerNumeroDigitado(valor);
  const valido = n !== undefined && n >= 0;
  const salvar = (e: FormEvent) => {
    e.preventDefault();
    if (valido) definir.mutate(n);
  };
  return (
    <form onSubmit={salvar} className="flex flex-wrap items-end gap-2">
      <div className="space-y-1">
        <Label htmlFor="teto-ia">Teto mensal (US$, 0 = sem limite)</Label>
        <Input
          id="teto-ia"
          inputMode="decimal"
          value={valor}
          onChange={(e) => setValor(e.target.value)}
          className="h-8 w-36"
        />
      </div>
      <Button type="submit" className="h-8 text-[13px]" disabled={definir.isPending || !valido}>
        {definir.isPending ? "Salvando…" : "Salvar teto"}
      </Button>
      {c.tetoProprio && (
        <Button
          variante="fantasma"
          className="h-8 text-[13px]"
          disabled={definir.isPending}
          onClick={() => definir.mutate(null)}
        >
          Voltar ao padrão
        </Button>
      )}
      <span role="status" className="text-xs text-muted-foreground">
        {!valido
          ? "Digite um valor, como 1.500 ou 99,90."
          : definir.isError
            ? "Não deu para gravar o teto."
            : definir.isSuccess
              ? "Teto gravado."
              : ""}
      </span>
    </form>
  );
}

// barras em pé, um por dia do mês; o dia sem gasto fica vazio
function PorDia({ c }: { c: Consumo }) {
  const dias = new Date(Number(c.mes.slice(0, 4)), Number(c.mes.slice(5, 7)), 0).getDate();
  const soma = new Array<number>(dias).fill(0);
  for (const d of c.porDia) {
    const i = Number(d.dia.slice(8, 10)) - 1;
    soma[i] = (soma[i] ?? 0) + d.centavos;
  }
  const max = Math.max(...soma, 1);
  const L = 12;
  const A = 100;
  return (
    <svg
      role="img"
      aria-label="Gasto da IA por dia"
      viewBox={`0 0 ${dias * L} ${A + 12}`}
      className="w-full text-[7px]"
    >
      {soma.map((v, i) => {
        const h = (v / max) * A;
        return (
          <g key={i}>
            <rect x={i * L + 1} y={A - h} width={L - 2} height={h} className="fill-primary">
              <title>{`Dia ${i + 1}: ${dolar(v)}`}</title>
            </rect>
            {(i + 1) % 5 === 1 && (
              <text
                x={i * L + L / 2}
                y={A + 9}
                textAnchor="middle"
                className="fill-muted-foreground"
              >
                {i + 1}
              </text>
            )}
          </g>
        );
      })}
    </svg>
  );
}
