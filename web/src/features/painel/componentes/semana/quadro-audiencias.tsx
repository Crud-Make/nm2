import type { PainelDaSemana } from "../../api/semana";
import { diaDaSemanaDe, diaMes, hora, plural } from "./formato";
import { BarrasDaSemana } from "./graficos";
import { Numero, Quadro } from "./pecas";

type Dados = PainelDaSemana["audiencias"];

function Legenda() {
  return (
    <div className="semana-suave flex gap-4 text-xs">
      <span className="flex items-center gap-1.5">
        <span className="size-2.5 rounded-sm bg-[var(--s-serie-1)]" aria-hidden />
        Audiências
      </span>
      <span className="flex items-center gap-1.5">
        <span className="size-2.5 rounded-sm bg-[var(--s-serie-2)]" aria-hidden />
        Prazos
      </span>
    </div>
  );
}

function Proximas({ itens }: { itens: Dados["proximas"] }) {
  if (itens.length === 0) {
    return <p className="semana-suave text-sm">Nenhuma audiência nesta semana</p>;
  }
  return (
    <ul className="text-sm">
      {itens.map((a) => (
        <li key={a.id} className="semana-linha flex items-center gap-3 py-2">
          <span className="semana-suave w-28 shrink-0 text-xs whitespace-nowrap tabular-nums">
            {diaDaSemanaDe(a.dataHora)} {diaMes(a.dataHora.slice(0, 10))} · {hora(a.dataHora)}
          </span>
          <a href={`/audiencias/${a.id}`} className="min-w-0 flex-1 truncate hover:underline">
            {a.titulo}
          </a>
          {a.link !== undefined && a.link !== "" && (
            <a
              href={a.link}
              target="_blank"
              rel="noreferrer"
              className="semana-link shrink-0 text-xs font-medium"
            >
              Entrar na sala
            </a>
          )}
        </li>
      ))}
    </ul>
  );
}

export function QuadroAudiencias({ dados, hoje }: { dados: Dados; hoje: string }) {
  const prazos = dados.porDia.reduce((s, d) => s + d.prazos, 0);
  return (
    <Quadro
      titulo="Audiências e agenda da semana"
      tom="royal"
      acao={{ rotulo: "Abrir audiências", para: "/audiencias" }}
    >
      <div className="flex items-end justify-between gap-3">
        <div>
          <Numero valor={dados.total} className="block text-4xl leading-none" />
          <span className="semana-suave text-xs">
            {dados.total === 1 ? "audiência na semana" : "audiências na semana"} ·{" "}
            {plural(prazos, "prazo", "prazos")}
          </span>
        </div>
        <Legenda />
      </div>
      <BarrasDaSemana dias={dados.porDia} hoje={hoje} />
      <Proximas itens={dados.proximas} />
    </Quadro>
  );
}
