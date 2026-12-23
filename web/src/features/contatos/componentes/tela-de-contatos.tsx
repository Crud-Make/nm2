import { Button } from "@/ui/button";
import { Carregando, EstadoErro, EstadoVazio, Esqueleto } from "@/ui/estado";
import { Input } from "@/ui/input";

import { termoUtil, useContatos } from "../api/contatos";
import { TabelaDeContatos } from "./tabela-de-contatos";
import { useBuscaAdiada } from "./use-busca-adiada";

interface Props {
  busca: string;
  aoBuscar: (termo: string) => void;
  aoAbrirConversa: (conversaId: string) => void;
}

// spec 060: achar o contato por nome ou telefone e abrir a conversa dele
export function TelaDeContatos({ busca, aoBuscar, aoAbrirConversa }: Props) {
  const { texto, setTexto, limpar } = useBuscaAdiada(busca, aoBuscar);
  return (
    <main className="max-w-7xl space-y-3 px-4 py-3">
      <header className="flex flex-wrap items-center gap-3">
        <h1 className="text-xl font-semibold">Contatos</h1>
        <Input
          type="search"
          aria-label="Buscar contato"
          placeholder="Nome ou telefone"
          className="h-8 max-w-xs text-[13px]"
          maxLength={80}
          value={texto}
          onChange={(e) => setTexto(e.target.value)}
        />
      </header>
      <Resultado termo={termoUtil(busca)} aoLimpar={limpar} aoAbrir={aoAbrirConversa} />
    </main>
  );
}

interface ResultadoProps {
  termo: string | undefined;
  aoLimpar: () => void;
  aoAbrir: (conversaId: string) => void;
}

function Resultado({ termo, aoLimpar, aoAbrir }: ResultadoProps) {
  const consulta = useContatos(termo);
  if (consulta.isPending) {
    return (
      <Carregando rotulo="Lendo os contatos">
        <Esqueleto className="h-64 w-full" />
      </Carregando>
    );
  }
  if (consulta.isError && !consulta.isFetchNextPageError) {
    return (
      <EstadoErro
        mensagem="Não foi possível ler os contatos."
        aoTentar={() => void consulta.refetch()}
      />
    );
  }
  const contatos = consulta.data.pages.flatMap((p) => p.itens);
  if (contatos.length > 0) {
    return <TabelaDeContatos contatos={contatos} consulta={consulta} aoAbrir={aoAbrir} />;
  }
  if (termo === undefined) {
    return (
      <EstadoVazio titulo="Nenhum contato ainda">
        Quem escrever pelo WhatsApp ou pelo Instagram aparece aqui.
      </EstadoVazio>
    );
  }
  return (
    <EstadoVazio titulo={`Nenhum contato com ${termo}`}>
      <Button variante="contorno" className="mt-2 h-8" onClick={aoLimpar}>
        Limpar busca
      </Button>
    </EstadoVazio>
  );
}
