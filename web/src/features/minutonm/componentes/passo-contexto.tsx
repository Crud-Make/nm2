import { Button } from "@/ui/button";
import { Carregando, EstadoErro, EstadoVazio, Esqueleto } from "@/ui/estado";

import { useDocumentos, type DocumentoDoProcesso } from "../api/arquivos";
import { ESTADOS_DO_DOCUMENTO } from "../formatacao";

interface Props {
  contatoId: string;
  marcados: string[];
  aoMudar: (ids: string[]) => void;
  aoSeguir: () => void;
}

// ficha e resumo da conversa entram sozinhos; aqui o advogado só escolhe os PDFs prontos
export function PassoContexto({ contatoId, marcados, aoMudar, aoSeguir }: Props) {
  return (
    <div className="space-y-3">
      <p className="text-sm">
        A ficha do cliente e o resumo da conversa já entram no contexto. Marque os documentos do
        processo que a peça deve usar.
      </p>
      <Documentos contatoId={contatoId} marcados={marcados} aoMudar={aoMudar} />
      <Button onClick={aoSeguir}>Seguir para o modelo</Button>
    </div>
  );
}

function Documentos({ contatoId, marcados, aoMudar }: Omit<Props, "aoSeguir">) {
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
      <EstadoVazio titulo="Nenhum documento do processo">
        A minuta usa só a ficha e a conversa. Suba o PDF abaixo para incluir o processo.
      </EstadoVazio>
    );
  }
  return <Marcaveis documentos={consulta.data} marcados={marcados} aoMudar={aoMudar} />;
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
          {d.nomeArquivo}
          {d.estado !== "pronto" && (
            <span className="text-muted-foreground">· {ESTADOS_DO_DOCUMENTO[d.estado]}</span>
          )}
        </label>
      ))}
    </fieldset>
  );
}
