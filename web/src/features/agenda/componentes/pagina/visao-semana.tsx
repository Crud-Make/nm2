import type { Evento } from "../../api/eventos";
import { CartaoDoEvento } from "./cartao-do-evento";
import { diaDaSemana, mesmoDia, somarDias } from "./datas";

const PRIMEIRA = 8;
const HORAS = Array.from({ length: 13 }, (_, i) => i + PRIMEIRA); // 8h às 20h, como no NM ONE
const ALTURA_DA_HORA = 60;

interface Props {
  inicio: Date;
  eventos: Evento[];
  aoAbrir: (evento: Evento) => void;
  aoCriar: (inicio: Date) => void;
}

function posicao(evento: Evento) {
  const data = new Date(evento.inicio ?? "");
  const topo = (data.getHours() - PRIMEIRA + data.getMinutes() / 60) * ALTURA_DA_HORA;
  const altura = Math.max(((evento.duracaoMin ?? 30) / 60) * ALTURA_DA_HORA, 24);
  return { top: Math.max(topo, 0), height: altura };
}

export function VisaoSemana({ inicio, eventos, aoAbrir, aoCriar }: Props) {
  const dias = Array.from({ length: 7 }, (_, i) => somarDias(inicio, i));
  const hoje = new Date();
  return (
    <div className="h-full overflow-y-auto rounded-lg border">
      <div className="sticky top-0 z-10 grid grid-cols-[3.5rem_repeat(7,1fr)] border-b bg-background">
        <span />
        {dias.map((dia) => (
          <div key={dia.toISOString()} className="py-2 text-center text-xs">
            <span className="text-muted-foreground">
              {diaDaSemana.format(dia).replace(".", "")}
            </span>{" "}
            <span className={mesmoDia(dia, hoje) ? "font-semibold text-primary" : "font-medium"}>
              {dia.getDate()}
            </span>
          </div>
        ))}
      </div>
      <div className="grid grid-cols-[3.5rem_repeat(7,1fr)]">
        <div>
          {HORAS.map((h) => (
            <div
              key={h}
              className="h-[60px] pt-1 pr-2 text-right text-xs text-muted-foreground tabular-nums"
            >
              {h}:00
            </div>
          ))}
        </div>
        {dias.map((dia) => (
          <div key={dia.toISOString()} className="relative border-l">
            {HORAS.flatMap((h) =>
              [0, 30].map((m) => {
                const slot = new Date(dia.getFullYear(), dia.getMonth(), dia.getDate(), h, m);
                return (
                  <button
                    key={`${h}:${m}`}
                    type="button"
                    aria-label={`Novo evento ${slot.toLocaleString("pt-BR", { dateStyle: "short", timeStyle: "short" })}`}
                    onClick={() => aoCriar(slot)}
                    className={`block h-[30px] w-full hover:bg-pairar ${m === 30 ? "border-b" : ""}`}
                  />
                );
              }),
            )}
            {eventos
              .filter((e) => e.inicio && mesmoDia(new Date(e.inicio), dia))
              .map((e) => (
                <CartaoDoEvento
                  key={e.id}
                  evento={e}
                  aoAbrir={aoAbrir}
                  className="absolute inset-x-0.5"
                  style={posicao(e)}
                />
              ))}
          </div>
        ))}
      </div>
    </div>
  );
}
