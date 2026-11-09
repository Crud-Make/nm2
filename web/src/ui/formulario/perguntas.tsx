import { CampoDaPergunta } from "./campo-da-pergunta";
import { visivel, type PerguntaDaPagina, type Respostas, type Valor } from "./respostas";

interface Props {
  perguntas: readonly PerguntaDaPagina[];
  respostas: Respostas;
  // o erro de uma pergunta: o local (obrigatória) ou o 422 do servidor, que traz o id
  erro?: { perguntaId: string; texto: string };
  aoMudar: (perguntaId: string, valor: Valor) => void;
}

// as perguntas na ordem, obedecendo o mostrarSe; usada na página pública e na prévia do editor
export function Perguntas({ perguntas, respostas, erro, aoMudar }: Props) {
  return (
    <div className="flex flex-col gap-5">
      {perguntas
        .filter((p) => visivel(p, respostas))
        .map((p) => (
          <Pergunta
            key={p.id}
            pergunta={p}
            valor={respostas[p.id]}
            erro={erro?.perguntaId === p.id ? erro.texto : undefined}
            aoMudar={(valor) => aoMudar(p.id, valor)}
          />
        ))}
    </div>
  );
}

const GRUPO = new Set<PerguntaDaPagina["tipo"]>([
  "escolha_unica",
  "varias_escolhas",
  "pessoas",
  "assinatura",
]);

interface PerguntaProps {
  pergunta: PerguntaDaPagina;
  valor: Valor | undefined;
  erro: string | undefined;
  aoMudar: (valor: Valor) => void;
}

function Pergunta({ pergunta, valor, erro, aoMudar }: PerguntaProps) {
  const idDoAviso = `${pergunta.id}-erro`;
  if (pergunta.tipo === "informacao") {
    return (
      <div className="flex flex-col gap-1">
        <p className="text-base font-medium">{pergunta.titulo}</p>
        {pergunta.ajuda !== undefined && (
          <p className="text-sm whitespace-pre-line text-muted-foreground">{pergunta.ajuda}</p>
        )}
      </div>
    );
  }
  // os de marcar e a assinatura não têm um campo só para o rótulo apontar
  const escolha = GRUPO.has(pergunta.tipo);
  const Rotulo = escolha ? "legend" : "label";
  const Caixa = escolha ? "fieldset" : "div";
  return (
    <Caixa className="flex flex-col gap-2">
      <Rotulo htmlFor={escolha ? undefined : pergunta.id} className="text-base font-medium">
        {pergunta.titulo}
        {pergunta.obrigatoria && <span className="text-muted-foreground"> (obrigatória)</span>}
      </Rotulo>
      {pergunta.ajuda !== undefined && (
        <p className="text-sm text-muted-foreground">{pergunta.ajuda}</p>
      )}
      <CampoDaPergunta
        pergunta={pergunta}
        valor={valor}
        invalido={erro !== undefined}
        idDoAviso={idDoAviso}
        aoMudar={aoMudar}
      />
      {erro !== undefined && (
        <p id={idDoAviso} role="alert" className="text-sm text-destructive">
          {erro}
        </p>
      )}
    </Caixa>
  );
}
