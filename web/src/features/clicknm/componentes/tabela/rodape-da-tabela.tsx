import type { Campo } from "../../api/campos";
import { useConsultaCard, type CardPainel, type DadosCard } from "../../api/paineis";
import type {
  ColunaVisualizacao,
  ConfigVisualizacao,
  DonoVisualizacao,
} from "../../api/visualizacoes";
import { formatarDuracao } from "../../tempo";
import { formatarMoeda } from "../campos/valores";
import { calculosDaColuna, chaveDaColuna, type Calculo } from "./colunas-da-tabela";

// o card não fica salvo em painel nenhum: o id só cumpre o formato do contrato
const ID_DO_CARD = "00000000-0000-4000-8000-000000000000";

const ROTULO: Record<Calculo, string> = { soma: "Soma", media: "Média", contagem: "Contagem" };

// a conta vem do servidor (consulta-card da 055-I) com o mesmo filtro, sobre todas as tarefas; as linhas
// fazem o card contar o mesmo conjunto da grade (fechadas e subtarefas como na config)
function cardDa(
  c: ColunaVisualizacao,
  calculo: Calculo,
  config: ConfigVisualizacao,
): CardPainel | undefined {
  const base = { id: ID_DO_CARD, titulo: ROTULO[calculo], largura: 1, filtro: config.filtros };
  if (calculo === "contagem") return { ...base, tipo: "contador" };
  if (c.campo === "estimativa" || c.campo === "pontos") {
    return { ...base, tipo: "calculo", operacao: calculo, campo: c.campo };
  }
  if (c.campo !== "campo" || c.campoId === undefined) return undefined;
  return { ...base, tipo: "calculo", operacao: calculo, campo: "campo", campoId: c.campoId };
}

function textoDoValor(d: DadosCard): string {
  if (d.tipo !== "valor") return "—";
  if (d.unidade === "minutos") return formatarDuracao(Math.round(d.valor) * 60);
  if (d.unidade === "moeda") return formatarMoeda(d.valor, d.moeda ?? "BRL");
  if (d.unidade === "tarefas") return d.valor === 1 ? "1 tarefa" : `${d.valor} tarefas`;
  return d.valor.toLocaleString("pt-BR", { maximumFractionDigits: 2 });
}

interface Props {
  dono: DonoVisualizacao;
  config: ConfigVisualizacao;
  coluna: ColunaVisualizacao;
  rotulo: string;
  campos: ReadonlyMap<string, Campo>;
  aoMudarCalculo?: (chave: string, calculo: Calculo | undefined) => void;
}

export function RodapeDaColuna(p: Props) {
  const chave = chaveDaColuna(p.coluna);
  const calculo = p.config.calculos?.[chave];
  const opcoes = calculosDaColuna(p.coluna, p.campos);
  return (
    <span className="flex items-center justify-end gap-1">
      {calculo !== undefined && <Valor {...p} calculo={calculo} />}
      {p.aoMudarCalculo !== undefined && (
        <select
          aria-label={`Cálculo de ${p.rotulo}`}
          value={calculo ?? ""}
          onChange={(e) => {
            const escolhido = opcoes.find((o) => o === e.target.value);
            p.aoMudarCalculo?.(chave, escolhido);
          }}
          className="h-6 rounded-md border border-input bg-card px-1 text-xs text-muted-foreground"
        >
          <option value="">Calcular</option>
          {opcoes.map((o) => (
            <option key={o} value={o}>
              {ROTULO[o]}
            </option>
          ))}
        </select>
      )}
    </span>
  );
}

function Valor(p: Props & { calculo: Calculo }) {
  const card = cardDa(p.coluna, p.calculo, p.config);
  return card === undefined ? null : <ValorDoCard {...p} card={card} />;
}

function ValorDoCard(p: Props & { calculo: Calculo; card: CardPainel }) {
  const { incluirFechadas, incluirSubtarefas, subtarefas } = p.config;
  const consulta = useConsultaCard({
    no: p.dono,
    card: p.card,
    linhas: { incluirFechadas, incluirSubtarefas, subtarefas },
  });
  const texto = consulta.isPending
    ? "…"
    : consulta.isError
      ? "Sem conta"
      : textoDoValor(consulta.data);
  return (
    <span className="text-xs tabular-nums" aria-label={`${ROTULO[p.calculo]}: ${texto}`}>
      <span className="text-muted-foreground">{ROTULO[p.calculo]}</span> {texto}
    </span>
  );
}
