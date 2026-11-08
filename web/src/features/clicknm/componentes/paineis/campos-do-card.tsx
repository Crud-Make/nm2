import type { CardPainel } from "../../api/paineis";
import { Ordenar } from "../visualizacoes/ferramentas/ordenar";
import type { DadosDoNo } from "../visualizacoes/use-dados-do-no";
import { CamposDaSprint, CamposDasMetas } from "./campos-de-sprint-e-metas";
import { CamposDoGrafico } from "./campos-do-grafico";
import { POR } from "./cards";
import { CLASSE_DO_CAMPO, Escolha, Numero } from "./escolha";

type De<T extends CardPainel["tipo"]> = Extract<CardPainel, { tipo: T }>;

interface Props {
  card: CardPainel;
  dados: DadosDoNo;
  aoMudar: (c: CardPainel) => void;
}

const OPERACOES = [
  ["soma", "Soma"],
  ["media", "Média"],
  ["minimo", "Mínimo"],
  ["maximo", "Máximo"],
] as const;

// o que muda de um tipo de card para outro; título, largura e filtro ficam no editor
export function CamposDoCard({ card, dados, aoMudar }: Props) {
  switch (card.tipo) {
    case "carga":
      return (
        <Escolha
          rotulo="Contar por"
          valor={card.por}
          opcoes={POR}
          aoMudar={(por) => aoMudar({ ...card, por })}
        />
      );
    case "lista":
      return <CamposDaLista card={card} dados={dados} aoMudar={aoMudar} />;
    case "calculo":
      return <Calculo card={card} dados={dados} aoMudar={aoMudar} />;
    case "grafico":
      return <CamposDoGrafico card={card} aoMudar={aoMudar} />;
    case "tempo":
      return <CamposDoTempo card={card} aoMudar={aoMudar} />;
    case "texto":
      return <CampoDoTexto card={card} aoMudar={aoMudar} />;
    case "link":
      return <CamposDoLink card={card} aoMudar={aoMudar} />;
    case "sprint":
      return <CamposDaSprint card={card} aoMudar={aoMudar} />;
    case "metas":
      return <CamposDasMetas card={card} aoMudar={aoMudar} />;
    default:
      return null;
  }
}

interface Do<T extends CardPainel["tipo"]> {
  card: De<T>;
  aoMudar: (c: CardPainel) => void;
}

function CamposDaLista({ card, dados, aoMudar }: Do<"lista"> & { dados: DadosDoNo }) {
  return (
    <>
      <Numero
        rotulo="Quantas tarefas"
        valor={card.limite}
        minimo={1}
        maximo={20}
        aoMudar={(limite) => aoMudar({ ...card, limite })}
      />
      <span className="text-xs text-texto-2">Ordenar</span>
      <Ordenar
        config={{ ordenarPor: card.ordenar }}
        campos={dados.campos}
        aoMudar={(c) => aoMudar({ ...card, ordenar: c.ordenarPor })}
      />
    </>
  );
}

function CamposDoLink({ card, aoMudar }: Do<"link">) {
  return (
    <>
      <Texto
        rotulo="Endereço"
        maximo={2000}
        valor={card.url}
        aoMudar={(url) => aoMudar({ ...card, url })}
      />
      <Texto
        rotulo="Texto do link"
        maximo={80}
        valor={card.rotulo}
        aoMudar={(rotulo) => aoMudar({ ...card, rotulo })}
      />
    </>
  );
}

function CamposDoTempo({ card, aoMudar }: Do<"tempo">) {
  return (
    <div className="flex gap-2">
      <Escolha
        rotulo="Por"
        valor={card.por}
        opcoes={[
          ["pessoa", "Pessoa"],
          ["dia", "Dia"],
        ]}
        aoMudar={(por) => aoMudar({ ...card, por })}
      />
      <Escolha
        rotulo="Período"
        valor={card.periodo}
        opcoes={[
          ["semana", "Esta semana"],
          ["mes", "Este mês"],
        ]}
        aoMudar={(periodo) => aoMudar({ ...card, periodo })}
      />
    </div>
  );
}

function CampoDoTexto({ card, aoMudar }: Do<"texto">) {
  return (
    <label className="flex flex-col gap-1">
      <span className="text-xs text-texto-2">Texto</span>
      <textarea
        maxLength={2000}
        rows={4}
        value={card.texto}
        onChange={(e) => aoMudar({ ...card, texto: e.target.value })}
        className="rounded-md border border-input bg-card p-2 text-[13px]"
      />
    </label>
  );
}

interface TextoProps {
  rotulo: string;
  maximo: number;
  valor: string;
  aoMudar: (v: string) => void;
}

function Texto({ rotulo, maximo, valor, aoMudar }: TextoProps) {
  return (
    <label className="flex flex-col gap-1">
      <span className="text-xs text-texto-2">{rotulo}</span>
      <input
        maxLength={maximo}
        value={valor}
        onChange={(e) => aoMudar(e.target.value)}
        className={CLASSE_DO_CAMPO}
      />
    </label>
  );
}

const FIXOS = ["estimativa", "pontos", "tempoLancado"] as const;

// o campo personalizado entra como "campo:<id>"; só número e moeda somam
function Calculo({ card, dados, aoMudar }: Do<"calculo"> & { dados: DadosDoNo }) {
  const numeros = dados.campos.filter((c) => c.tipo === "numero" || c.tipo === "moeda");
  const opcoes = [
    ["estimativa", "Estimativa"],
    ["pontos", "Pontos"],
    ["tempoLancado", "Tempo lançado"],
    ...numeros.map((c) => [`campo:${c.id}`, c.nome] as const),
  ] as const;
  const valor = card.campo === "campo" ? `campo:${card.campoId ?? ""}` : card.campo;
  const mudarCampo = (v: string) => {
    const { campoId: _, ...resto } = card;
    const fixo = FIXOS.find((f) => f === v);
    if (fixo !== undefined) aoMudar({ ...resto, campo: fixo });
    else aoMudar({ ...resto, campo: "campo", campoId: v.slice(6) });
  };
  return (
    <div className="flex gap-2">
      <Escolha
        rotulo="Conta"
        valor={card.operacao}
        opcoes={OPERACOES}
        aoMudar={(operacao) => aoMudar({ ...card, operacao })}
      />
      <Escolha rotulo="De" valor={valor} opcoes={opcoes} aoMudar={mudarCampo} />
    </div>
  );
}
