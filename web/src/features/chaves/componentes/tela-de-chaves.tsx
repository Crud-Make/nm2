import { ehStatus } from "@/api/erro";
import { AvisoDeFalha, Carregando, EstadoErro, EstadoVazio, Esqueleto } from "@/ui/estado";

import { useChaves } from "../api/chaves";
import { ChaveDoGoogle } from "./chave-do-google";
import { LinhaDaChave } from "./linha-da-chave";

// não dono: a API dá 404 e a tela mostra "Página não encontrada" (spec 025, cenário 9)
// embutida: dentro de Conexões, sem o título e a margem da página
export function TelaDeChaves({ embutida = false }: { embutida?: boolean }) {
  const consulta = useChaves();
  if (consulta.isLoadingError && ehStatus(consulta.error, 404)) {
    return <EstadoVazio titulo="Página não encontrada" />;
  }
  return (
    <main className={embutida ? "space-y-3" : "max-w-4xl space-y-3 px-4 py-3"}>
      <div className={embutida ? "hidden" : "space-y-1"}>
        <h1 className="text-xl font-semibold">Chaves</h1>
        <p className="text-sm text-muted-foreground">
          Chaves dos provedores que os agentes e a base de conhecimento usam. A chave nova é testada
          no provedor antes de valer.
        </p>
      </div>
      <AvisoDeFalha consulta={consulta} />
      {consulta.isPending ? (
        <Carregando rotulo="Lendo as chaves">
          <Esqueleto className="h-40 w-full" />
        </Carregando>
      ) : consulta.isLoadingError ? (
        <EstadoErro
          mensagem="Não foi possível ler as chaves."
          aoTentar={() => void consulta.refetch()}
        />
      ) : (
        <ul className="divide-y border-y">
          {consulta.data
            .filter((chave) => !chave.provedor.startsWith("google_"))
            .map((chave) => (
              <LinhaDaChave key={chave.provedor} chave={chave} />
            ))}
          <ChaveDoGoogle chaves={consulta.data.filter((c) => c.provedor.startsWith("google_"))} />
        </ul>
      )}
    </main>
  );
}
