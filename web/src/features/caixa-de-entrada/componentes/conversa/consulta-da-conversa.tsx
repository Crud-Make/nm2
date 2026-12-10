import {
  conflitoDaResposta,
  type Consulta,
  useConsultas,
  useResponderConsulta,
} from "../../api/consultas";
import { dataEHoraDoEscritorio, tempoDeEspera } from "../../formatacao";
import {
  quemFez,
  ROTULO_DO_AUTOR,
  ROTULO_DO_TIPO,
  separarConsultas,
  ultimaResposta,
} from "../../regras/consulta";
import { ConsultasFechadas } from "./consultas-fechadas";
import { RespostaDaConsulta } from "./resposta-da-consulta";

const FAIXA =
  "flex min-h-10 shrink-0 flex-wrap items-center gap-x-3 px-3 py-2 text-sm md:px-5";
const LINK =
  "shrink-0 font-medium text-canal-acento-texto underline-offset-2 hover:underline focus-visible:ring-2 focus-visible:ring-ring focus-visible:outline-none";

// o agente pediu ajuda sem passar a conversa; a equipe decide aqui (spec 021, cenários 5 e 12)
export function ConsultaDaConversa({ conversaId }: { conversaId: string }) {
  const consultas = useConsultas(conversaId);
  // carregando e sem consulta não ocupam a faixa: a maioria das conversas não tem consulta
  if (consultas.isPending) {
    return (
      <p role="status" className="sr-only">
        Lendo a consulta à equipe
      </p>
    );
  }
  if (consultas.isError) {
    return (
      <div role="alert" className={`${FAIXA} border-b bg-card`}>
        <span className="text-muted-foreground">
          Não foi possível ler a consulta à equipe.
        </span>
        <button
          type="button"
          onClick={() => void consultas.refetch()}
          className={LINK}
        >
          Tentar de novo
        </button>
      </div>
    );
  }
  return <FaixaDaConsulta conversaId={conversaId} consultas={consultas.data} />;
}

function FaixaDaConsulta({
  conversaId,
  consultas,
}: {
  conversaId: string;
  consultas: Consulta[];
}) {
  const responder = useResponderConsulta(conversaId);
  const { aberta, fechadas } = separarConsultas(consultas);
  // o aviso do 409 fica enquanto a tela mostra aquela consulta
  const daMesma =
    aberta === undefined || aberta.id === responder.variables?.consultaId;
  const conflito = daMesma ? conflitoDaResposta(responder.error) : undefined;
  if (aberta === undefined && fechadas.length === 0 && conflito === undefined)
    return null;
  return (
    <section
      aria-label="Consulta à equipe"
      className="max-h-[35vh] shrink-0 overflow-y-auto border-b bg-card"
    >
      {conflito !== undefined && (
        <p role="alert" className="px-3 pt-2 text-sm text-destructive md:px-5">
          {conflito === "assumida"
            ? "Outra pessoa já assumiu esta conversa."
            : "Outra pessoa já respondeu esta consulta. Veja abaixo como ela ficou."}
        </p>
      )}
      {aberta !== undefined && (
        <ConsultaAberta consulta={aberta} responder={responder} />
      )}
      <ConsultasFechadas consultas={fechadas} />
    </section>
  );
}

interface AbertaProps {
  consulta: Consulta;
  responder: ReturnType<typeof useResponderConsulta>;
}

function ConsultaAberta({ consulta, responder }: AbertaProps) {
  return (
    <div className="space-y-2 px-3 py-2.5 text-sm md:px-5">
      <p className="flex flex-wrap items-baseline gap-x-2 text-xs">
        <span className="font-semibold text-canal-acento-texto">
          Consulta à equipe
        </span>
        <span className="text-texto-2">
          O atendimento automático pediu ajuda
        </span>
        <span className="ml-auto text-muted-foreground tabular-nums">
          aberta {tempoDeEspera(consulta.abertaEm)}
        </span>
      </p>
      <h3 className="font-semibold">
        {consulta.titulo}
        <span className="ml-2 text-xs font-normal text-muted-foreground">
          {ROTULO_DO_TIPO[consulta.tipo]}
        </span>
      </h3>
      <dl className="space-y-1.5">
        <Detalhe termo="O que está acontecendo" texto={consulta.situacao} />
        <Detalhe termo="O que falta" texto={consulta.falta} />
      </dl>
      <FalasCongeladas falas={consulta.falas} />
      {consulta.status === "aguardando_equipe" ? (
        <RespostaDaConsulta
          key={consulta.id}
          consultaId={consulta.id}
          responder={responder}
        />
      ) : (
        <EsperandoOCliente consulta={consulta} />
      )}
    </div>
  );
}

function Detalhe({ termo, texto }: { termo: string; texto: string }) {
  return (
    <div>
      <dt className="text-xs font-medium text-texto-2">{termo}</dt>
      <dd className="whitespace-pre-line">{texto}</dd>
    </div>
  );
}

function FalasCongeladas({ falas }: { falas: Consulta["falas"] }) {
  if (falas.length === 0) return null;
  return (
    <details>
      <summary className="w-fit cursor-pointer rounded text-xs font-medium text-texto-2 underline-offset-2 hover:underline focus-visible:ring-2 focus-visible:ring-ring focus-visible:outline-none">
        Falas de quando pediu ajuda ({falas.length})
      </summary>
      <ol className="mt-1.5 space-y-1 border-l-2 pl-3">
        {/* lista congelada ao abrir: a posição é a identidade (duas falas podem ter o mesmo instante) */}
        {falas.map((fala, posicao) => (
          <li key={posicao}>
            <span className="text-xs font-medium text-texto-2">
              {ROTULO_DO_AUTOR[fala.autor]}
              <span className="ml-1.5 font-normal text-muted-foreground tabular-nums">
                {dataEHoraDoEscritorio(fala.enviadaEm)}
              </span>
            </span>
            <p className="whitespace-pre-line">{fala.texto}</p>
          </li>
        ))}
      </ol>
    </details>
  );
}

// em aguardando_cliente a equipe já respondeu: sem as três respostas até o cliente trazer o que falta (cenário 8)
function EsperandoOCliente({ consulta }: { consulta: Consulta }) {
  const pedido = ultimaResposta(consulta);
  return (
    <p className="rounded-md bg-muted px-3 py-2">
      <span className="font-medium">Esperando o cliente</span>
      {pedido?.texto !== undefined && (
        <span className="block text-texto-2">
          {quemFez(pedido)} pediu: {pedido.texto}
        </span>
      )}
    </p>
  );
}
