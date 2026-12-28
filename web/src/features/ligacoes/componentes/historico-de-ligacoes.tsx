import { useId, useState } from "react";

import { Button } from "@/ui/button";
import { AvisoDeFalha, Carregando, EstadoErro, Esqueleto } from "@/ui/estado";

import { useLigacoesDoContato } from "../api/ligacoes";
import { EnviarAudioDialog } from "./enviar-audio-dialog";
import { ItemDaLigacao } from "./item-da-ligacao";

export interface UsuarioDasLigacoes {
  id: string;
  admin: boolean;
}

interface Props {
  contatoId: string;
  usuario: UsuarioDasLigacoes;
}

// o registro das ligações do contato, da mais nova para a mais velha (spec 050, item 10)
interface ListaProps {
  ligacoes: Parameters<typeof ItemDaLigacao>[0]["ligacao"][];
  usuario: Props["usuario"];
}

function Lista({ ligacoes, usuario }: ListaProps) {
  return (
    <ul className="space-y-2">
      {ligacoes.map((l) => (
        <ItemDaLigacao
          key={l.id}
          ligacao={l}
          podeApagar={usuario.admin || l.enviadoPorId === usuario.id}
        />
      ))}
    </ul>
  );
}

export function HistoricoDeLigacoes({ contatoId, usuario }: Props) {
  const consulta = useLigacoesDoContato(contatoId);
  const [enviando, setEnviando] = useState(false);
  const titulo = useId();
  return (
    <section aria-labelledby={titulo} className="space-y-2">
      <div className="flex items-center justify-between gap-2">
        <h3 id={titulo} className="text-sm font-medium">
          Ligações com este contato
        </h3>
        <Button variante="contorno" className="h-7 px-2 text-xs" onClick={() => setEnviando(true)}>
          Enviar áudio da ligação
        </Button>
      </div>
      <AvisoDeFalha consulta={consulta} />
      {consulta.isPending ? (
        <Carregando rotulo="Carregando as ligações">
          <Esqueleto className="h-12 w-full" />
        </Carregando>
      ) : consulta.isLoadingError ? (
        <EstadoErro
          mensagem="Não consegui carregar as ligações."
          aoTentar={() => void consulta.refetch()}
        />
      ) : consulta.data.length === 0 ? (
        <p className="text-xs text-muted-foreground">Nenhuma ligação registrada</p>
      ) : (
        <Lista ligacoes={consulta.data} usuario={usuario} />
      )}
      {enviando && <EnviarAudioDialog contatoId={contatoId} aoFechar={() => setEnviando(false)} />}
    </section>
  );
}
