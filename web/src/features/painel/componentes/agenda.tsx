import { cn } from "cn";
import { useState } from "react";

import { Button } from "@/ui/button";

import { useAudienciasDoMes } from "../api/audiencias";
import type { PainelJuridico } from "../api/juridico";
import { diaEmSaoPaulo, diaPorExtenso, hora } from "../formatacao";
import { Icone } from "./icones";
import { Bloco } from "./pecas";

const MES = new Intl.DateTimeFormat("pt-BR", { month: "long", year: "numeric", timeZone: "UTC" });
const SEMANA = ["D", "S", "T", "Q", "Q", "S", "S"];

function iso(ano: number, mes: number, dia: number): string {
  return new Date(Date.UTC(ano, mes, dia)).toISOString().slice(0, 10);
}

interface Marca {
  tem: boolean;
  fatal: boolean;
}

// spec 072, cenário 5 (NM ONE MiniAgendaCard): mês com setas, ponto no dia com compromisso, vermelho com prazo fatal
export function MinhaAgenda({ tarefas }: { tarefas: PainelJuridico["tarefas"] }) {
  const hoje = diaEmSaoPaulo(new Date());
  const [mes, setMes] = useState(() => ({
    ano: Number(hoje.slice(0, 4)),
    mes: Number(hoje.slice(5, 7)) - 1,
  }));
  const [escolhido, setEscolhido] = useState(hoje);
  const inicio = new Date(Date.UTC(mes.ano, mes.mes, 1));
  const fim = new Date(Date.UTC(mes.ano, mes.mes + 1, 1));
  // margem de um dia nas pontas: o mês é no fuso de São Paulo, o filtro é por instante
  const de = new Date(inicio.getTime() - 86_400_000).toISOString();
  const ate = new Date(fim.getTime() + 86_400_000).toISOString();
  const audiencias = useAudienciasDoMes(de, ate);

  const marcas = new Map<string, Marca>();
  const marcar = (dia: string, fatal: boolean) => {
    const m = marcas.get(dia) ?? { tem: false, fatal: false };
    marcas.set(dia, { tem: true, fatal: m.fatal || fatal });
  };
  for (const a of audiencias.data ?? []) marcar(diaEmSaoPaulo(a.dataHora), false);
  for (const t of tarefas) {
    if (t.prazo !== undefined && t.status !== "concluida")
      marcar(diaEmSaoPaulo(t.prazo), t.prazoFatal);
  }

  const vazios = inicio.getUTCDay();
  const totalDias = new Date(Date.UTC(mes.ano, mes.mes + 1, 0)).getUTCDate();
  const andar = (n: number) =>
    setMes((m) => {
      const d = new Date(Date.UTC(m.ano, m.mes + n, 1));
      return { ano: d.getUTCFullYear(), mes: d.getUTCMonth() };
    });

  const audDoDia = (audiencias.data ?? [])
    .filter((a) => diaEmSaoPaulo(a.dataHora) === escolhido)
    .sort((a, b) => a.dataHora.localeCompare(b.dataHora));
  const tarDoDia = tarefas.filter(
    (t) => t.prazo !== undefined && diaEmSaoPaulo(t.prazo) === escolhido,
  );

  return (
    <Bloco icone="calendario" titulo="Minha Agenda">
      <div className="flex items-center justify-between">
        <Button
          variante="fantasma"
          className="size-7 p-0"
          aria-label="Mês anterior"
          onClick={() => andar(-1)}
        >
          <Icone nome="esquerda" />
        </Button>
        <span className="text-sm font-medium capitalize">{MES.format(inicio)}</span>
        <Button
          variante="fantasma"
          className="size-7 p-0"
          aria-label="Próximo mês"
          onClick={() => andar(1)}
        >
          <Icone nome="direita" />
        </Button>
      </div>
      <div className="mt-2 grid grid-cols-7 gap-0.5 text-center text-xs">
        {SEMANA.map((s, i) => (
          <span key={i} className="py-1 text-muted-foreground">
            {s}
          </span>
        ))}
        {Array.from({ length: vazios }, (_, i) => (
          <span key={`v${i}`} />
        ))}
        {Array.from({ length: totalDias }, (_, i) => {
          const dia = iso(mes.ano, mes.mes, i + 1);
          const marca = marcas.get(dia);
          return (
            <button
              key={dia}
              type="button"
              aria-pressed={dia === escolhido}
              aria-label={diaPorExtenso(dia)}
              onClick={() => setEscolhido(dia)}
              className={cn(
                "relative grid h-8 place-items-center rounded-md tabular-nums hover:bg-muted",
                dia === hoje && "font-semibold text-primary",
                dia === escolhido && "bg-primary text-primary-foreground hover:bg-primary",
                marca?.fatal === true && dia !== escolhido && "text-destructive",
              )}
            >
              {i + 1}
              {marca?.tem === true && (
                <span
                  aria-hidden
                  className={cn(
                    "absolute bottom-1 size-1 rounded-full",
                    marca.fatal
                      ? "bg-destructive"
                      : dia === escolhido
                        ? "bg-primary-foreground"
                        : "bg-primary",
                  )}
                />
              )}
            </button>
          );
        })}
      </div>
      <div className="mt-3 border-t pt-3">
        <p className="text-xs font-medium text-muted-foreground">{diaPorExtenso(escolhido)}</p>
        {audiencias.isError && (
          <p className="mt-1 text-xs text-destructive">
            Não deu para carregar as audiências do mês.
          </p>
        )}
        {audDoDia.length === 0 && tarDoDia.length === 0 ? (
          <p className="mt-1 text-sm text-muted-foreground">Nada marcado neste dia.</p>
        ) : (
          <ul className="mt-1 space-y-1 text-sm">
            {audDoDia.map((a) => (
              <li key={a.id}>
                <a href={`/audiencias/${a.id}`} className="flex gap-2 hover:underline">
                  <span className="w-11 shrink-0 text-muted-foreground tabular-nums">
                    {hora(a.dataHora)}
                  </span>
                  <span className="truncate">Audiência · {a.cliente.nome}</span>
                </a>
              </li>
            ))}
            {tarDoDia.map((t) => (
              <li key={t.tarefaId} className="flex gap-2">
                <span className="w-11 shrink-0 text-muted-foreground tabular-nums">
                  {t.prazo !== undefined ? hora(t.prazo) : ""}
                </span>
                <span className={cn("truncate", t.prazoFatal && "text-destructive")}>
                  {t.titulo}
                </span>
              </li>
            ))}
          </ul>
        )}
      </div>
    </Bloco>
  );
}
