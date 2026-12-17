import type { PainelDaSemana } from "../../api/semana";
import { Rosca, type FatiaDaRosca } from "./graficos";
import { Contagem, Quadro } from "./pecas";

type Dados = PainelDaSemana["pastas"];
type Status = Dados["porStatus"][number]["status"];

const STATUS: Record<Status, { rotulo: string; cor: string }> = {
  falta_documento: { rotulo: "Falta documento", cor: "var(--s-esc-1)" },
  em_andamento: { rotulo: "Em andamento", cor: "var(--s-esc-2)" },
  pronto_para_protocolo: {
    rotulo: "Pronto para protocolo",
    cor: "var(--s-esc-3)",
  },
  feito_protocolo: { rotulo: "Protocolado", cor: "var(--s-esc-4)" },
  acompanhar: { rotulo: "Acompanhar", cor: "var(--s-esc-5)" },
  concluido: { rotulo: "Concluído", cor: "var(--s-neutro)" },
};
const ORDEM: Status[] = [
  "falta_documento",
  "em_andamento",
  "pronto_para_protocolo",
  "feito_protocolo",
  "acompanhar",
  "concluido",
];

function fatias(porStatus: Dados["porStatus"]): FatiaDaRosca[] {
  return ORDEM.map((status) => ({
    chave: status,
    rotulo: STATUS[status].rotulo,
    cor: STATUS[status].cor,
    valor: porStatus.find((s) => s.status === status)?.total ?? 0,
  }));
}

export function QuadroPastas({ dados }: { dados: Dados }) {
  const lista = fatias(dados.porStatus);
  const total = lista.reduce((s, f) => s + f.valor, 0);
  return (
    <Quadro
      titulo="Pastas"
      tom="skyline"
      acao={{ rotulo: "Abrir controladoria", para: "/controladoria" }}
    >
      <div className="grid grid-cols-3 gap-4">
        <Contagem rotulo="pendentes de documento" valor={dados.pendentesDocumento} />
        <Contagem rotulo="precisam de atenção" valor={dados.precisamAtencao} alerta="atencao" />
        <Contagem rotulo="finalizadas na semana" valor={dados.finalizadasSemana} />
      </div>
      {total === 0 ? (
        <p className="semana-suave text-sm">Nenhuma pasta aberta</p>
      ) : (
        <div className="flex items-center gap-5">
          <Rosca fatias={lista} centro={String(total)} />
          <ul className="min-w-0 flex-1 space-y-1.5 text-sm">
            {lista.map((f) => (
              <li key={f.chave} className="flex items-center gap-2">
                <span
                  className="size-2.5 shrink-0 rounded-sm"
                  style={{ background: f.cor }}
                  aria-hidden
                />
                <span className="min-w-0 flex-1 truncate">{f.rotulo}</span>
                <span className="font-medium tabular-nums">{f.valor}</span>
              </li>
            ))}
          </ul>
        </div>
      )}
    </Quadro>
  );
}
