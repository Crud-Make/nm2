import { AvisoDeFalha, Carregando, EstadoErro, Esqueleto } from "@/ui/estado";

import { useLigacao } from "../api/ligacoes";
import { ParecerDaLigacao } from "./parecer-da-ligacao";

// o parecer só é buscado quando a pessoa abre a ligação
export function DetalheDaLigacao({ id }: { id: string }) {
  const consulta = useLigacao(id, true);
  if (consulta.isPending) {
    return (
      <Carregando rotulo="Carregando o parecer">
        <Esqueleto className="h-16 w-full" />
      </Carregando>
    );
  }
  if (consulta.isLoadingError) {
    return (
      <EstadoErro
        mensagem="Não consegui abrir o parecer."
        aoTentar={() => void consulta.refetch()}
      />
    );
  }
  const { parecer, transcricao } = consulta.data;
  if (parecer === undefined) {
    return (
      <p className="text-xs text-muted-foreground">
        Esta ligação não tem parecer. A gravação continua guardada.
      </p>
    );
  }
  return (
    <>
      <AvisoDeFalha consulta={consulta} />
      <ParecerDaLigacao parecer={parecer} transcricao={transcricao} />
    </>
  );
}
