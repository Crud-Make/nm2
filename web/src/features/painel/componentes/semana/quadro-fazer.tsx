import type { PainelDaSemana } from "../../api/semana";
import { diaMes, hora } from "./formato";
import { Anel, Contagem, Quadro } from "./pecas";

type Dados = PainelDaSemana["fazer"];

function Tarefas({ itens, hoje }: { itens: Dados["tarefas"]; hoje: string }) {
  if (itens.length === 0) return <p className="semana-suave text-sm">Nada para hoje</p>;
  return (
    <ul className="text-sm">
      {itens.map((t) => (
        <li key={t.id} className="semana-linha flex items-center gap-3 py-2">
          <span className="min-w-0 flex-1 truncate">{t.titulo}</span>
          {t.responsavelNome !== undefined && (
            <span className="semana-suave hidden shrink-0 text-xs sm:inline">
              {t.responsavelNome}
            </span>
          )}
          <span
            className={
              t.atrasada
                ? "semana-erro shrink-0 text-xs font-medium tabular-nums"
                : "semana-suave shrink-0 text-xs tabular-nums"
            }
          >
            {t.atrasada ? `Atrasada · ${diaMes(t.prazo.slice(0, 10))}` : prazoDeHoje(t.prazo, hoje)}
          </span>
        </li>
      ))}
    </ul>
  );
}

function prazoDeHoje(prazo: string, hoje: string): string {
  return prazo.slice(0, 10) === hoje
    ? `hoje ${hora(prazo)}`
    : `${diaMes(prazo.slice(0, 10))} ${hora(prazo)}`;
}

export function QuadroFazer({ dados, hoje }: { dados: Dados; hoje: string }) {
  const total = dados.concluidasHoje + dados.hoje;
  return (
    <Quadro
      titulo="O que fazer hoje"
      tom="eletrico"
      acao={{ rotulo: "Abrir tarefas", para: "/tarefas" }}
    >
      <div className="flex items-center gap-5">
        <Anel feitas={dados.concluidasHoje} total={total} rotulo="Concluídas hoje" />
        <div className="grid flex-1 grid-cols-2 gap-x-4 gap-y-3 sm:grid-cols-4">
          <Contagem rotulo="para hoje" valor={dados.hoje} />
          <Contagem rotulo="atrasadas" valor={dados.atrasadas} alerta="atencao" />
          <Contagem rotulo="prazos fatais" valor={dados.fatais} alerta="erro" />
          <Contagem rotulo="lembretes" valor={dados.lembretes} />
        </div>
      </div>
      <p className="semana-suave text-xs tabular-nums">
        {dados.concluidasHoje} de {total} concluídas hoje
      </p>
      <Tarefas itens={dados.tarefas} hoje={hoje} />
    </Quadro>
  );
}
