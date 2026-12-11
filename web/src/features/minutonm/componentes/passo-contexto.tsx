import { Button } from "@/ui/button";
import { Carregando, EstadoErro, EstadoVazio, Esqueleto } from "@/ui/estado";

import { useDocumentos, type DocumentoDoProcesso } from "../api/arquivos";
import type { Julgado } from "../api/jurisprudencia";
import type { ArtigoEscolhido } from "../api/legislacao";
import { estadoDoDocumento } from "../formatacao";
import { JurisprudenciaDoPedido } from "./jurisprudencia-do-pedido";
import { LegislacaoDoPedido } from "./legislacao-do-pedido";
import { PesquisaProfundaDoPedido } from "./pesquisa-profunda";

interface Props {
  contatoId: string;
  marcados: string[];
  aoMudar: (ids: string[]) => void;
  sigilosa: boolean;
  aoMudarSigilo: (sigilosa: boolean) => void;
  aoSeguir: () => void;
}

interface PropsDoPasso extends Props {
  artigos: ArtigoEscolhido[];
  aoMudarArtigos: (artigos: ArtigoEscolhido[]) => void;
  pesquisaId: string;
  aoMudarPesquisa: (pesquisaId: string) => void;
  julgados: Julgado[];
  aoMudarJulgados: (julgados: Julgado[]) => void;
}

// ficha e resumo da conversa entram sozinhos; aqui o advogado escolhe os documentos prontos e a legislação
export function PassoContexto(passo: PropsDoPasso) {
  const {
    aoSeguir,
    artigos,
    aoMudarArtigos,
    julgados,
    aoMudarJulgados,
    pesquisaId,
    aoMudarPesquisa,
    ...props
  } = passo;
  return (
    <div className="space-y-3">
      <p className="text-sm">
        A ficha do cliente e o resumo da conversa já entram no contexto. Marque os documentos do
        processo que a peça deve usar.
      </p>
      <Documentos {...props} />
      <LegislacaoDoPedido escolhidos={artigos} aoMudar={aoMudarArtigos} />
      <JurisprudenciaDoPedido
        escolhidos={julgados}
        aoMudar={aoMudarJulgados}
        documentoIds={props.marcados}
        sigilosa={props.sigilosa}
      />
      <PesquisaProfundaDoPedido
        sigilosa={props.sigilosa}
        anexada={pesquisaId}
        aoAnexar={aoMudarPesquisa}
      />
      <Button onClick={aoSeguir}>Seguir para o modelo</Button>
    </div>
  );
}

function Documentos({ contatoId, ...props }: Omit<Props, "aoSeguir">) {
  const consulta = useDocumentos(contatoId);
  if (consulta.isPending) {
    return (
      <Carregando rotulo="Lendo os documentos do contexto">
        <Esqueleto className="h-12 w-full" />
      </Carregando>
    );
  }
  if (consulta.isError) {
    return (
      <EstadoErro
        mensagem="Não foi possível ler os documentos do cliente."
        aoTentar={() => void consulta.refetch()}
      />
    );
  }
  if (consulta.data.length === 0) {
    return (
      <>
        <EstadoVazio titulo="Nenhum documento do processo">
          A minuta usa só a ficha e a conversa. Suba o PDF, cole um texto ou adicione um link abaixo
          para incluir o processo.
        </EstadoVazio>
        <SegredoDeJustica {...props} travada={false} />
      </>
    );
  }
  const travada = consulta.data.some((d) => d.sigiloso === true && props.marcados.includes(d.id));
  return (
    <>
      <Marcaveis documentos={consulta.data} marcados={props.marcados} aoMudar={props.aoMudar} />
      <SegredoDeJustica {...props} travada={travada} />
    </>
  );
}

interface PropsMarcaveis {
  documentos: DocumentoDoProcesso[];
  marcados: string[];
  aoMudar: (ids: string[]) => void;
}

// só os prontos se marcam; os outros aparecem com o estado
function Marcaveis({ documentos, marcados, aoMudar }: PropsMarcaveis) {
  const alternar = (id: string, marcar: boolean) =>
    aoMudar(marcar ? [...marcados, id] : marcados.filter((m) => m !== id));
  return (
    <fieldset className="space-y-1">
      <legend className="text-sm font-medium">Documentos que entram no contexto</legend>
      {documentos.map((d) => (
        <label key={d.id} className="flex items-center gap-2 text-sm">
          <input
            type="checkbox"
            disabled={d.estado !== "pronto"}
            checked={marcados.includes(d.id)}
            onChange={(e) => alternar(d.id, e.target.checked)}
          />
          {d.titulo ?? d.nomeArquivo}
          {d.sigiloso === true && <span className="text-muted-foreground">· sigiloso</span>}
          {d.estado !== "pronto" && (
            <span className="text-muted-foreground">· {estadoDoDocumento(d)}</span>
          )}
        </label>
      ))}
    </fieldset>
  );
}

interface PropsDoSegredo {
  sigilosa: boolean;
  aoMudarSigilo: (sigilosa: boolean) => void;
  travada: boolean;
}

// documento sigiloso escolhido deixa a minuta sigilosa sem opção de desmarcar
function SegredoDeJustica({ sigilosa, aoMudarSigilo, travada }: PropsDoSegredo) {
  return (
    <div className="space-y-1">
      <label className="flex items-center gap-2 text-sm font-medium">
        <input
          type="checkbox"
          checked={sigilosa || travada}
          disabled={travada}
          onChange={(e) => aoMudarSigilo(e.target.checked)}
        />
        Segredo de justiça
      </label>
      <p className="text-sm text-muted-foreground">
        Os nomes de terceiros ficam escondidos da IA, e só você e o admin veem a minuta.
        {travada && " Marcada porque um documento escolhido é sigiloso."}
      </p>
    </div>
  );
}
