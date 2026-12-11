import { cn } from "cn";

import { Carregando, EstadoErro, Esqueleto } from "@/ui/estado";

import { useEstilo, type Estilo } from "../api/estilo";
import { ESTADOS_DO_DOCUMENTO } from "../formatacao";
import { EnviarPeca } from "./meu-estilo";
import { MAXIMO_DE_PECAS } from "./rascunho-do-perfil";

type Peca = Estilo["pecas"][number];

interface Props {
  legenda: string;
  marcados: string[];
  aoMudar: (ids: string[]) => void;
  // o assistente só lê peças prontas
  soProntas?: boolean;
}

// as peças de exemplo saem de "Meu estilo"; dá para enviar peça nova aqui mesmo
export function PecasDoPerfil({
  legenda,
  marcados,
  aoMudar,
  soProntas = false,
}: Props) {
  const consulta = useEstilo();
  return (
    <fieldset className="space-y-2">
      <div className="flex flex-wrap items-center justify-between gap-2">
        <legend className="text-sm font-medium">{legenda}</legend>
        <EnviarPeca />
      </div>
      {consulta.isPending ? (
        <Carregando rotulo="Lendo as suas peças">
          <Esqueleto className="h-16 w-full" />
        </Carregando>
      ) : consulta.isError ? (
        <EstadoErro
          mensagem="Não foi possível ler as suas peças."
          aoTentar={() => void consulta.refetch()}
        />
      ) : (
        <ListaDePecas
          pecas={consulta.data.pecas}
          marcados={marcados}
          aoMudar={aoMudar}
          soProntas={soProntas}
        />
      )}
    </fieldset>
  );
}

function ListaDePecas(p: Omit<Props, "legenda"> & { pecas: Peca[] }) {
  if (p.pecas.length === 0) {
    return (
      <p className="text-sm text-muted-foreground">
        Nenhuma peça sua enviada ainda.
      </p>
    );
  }
  const cheio = p.marcados.length >= MAXIMO_DE_PECAS;
  const alternar = (id: string) =>
    p.aoMudar(
      p.marcados.includes(id)
        ? p.marcados.filter((m) => m !== id)
        : [...p.marcados, id],
    );
  return (
    <ul className="divide-y border-y">
      {p.pecas.map((peca) => {
        const marcada = p.marcados.includes(peca.id);
        const pronta = peca.estado === "pronto";
        const bloqueada =
          (!marcada && cheio) || (p.soProntas === true && !pronta);
        return (
          <li key={peca.id}>
            <label className="flex cursor-pointer items-center gap-3 py-2 text-sm">
              <input
                type="checkbox"
                checked={marcada}
                disabled={bloqueada}
                onChange={() => alternar(peca.id)}
              />
              <span className="min-w-0 flex-1 truncate">
                {peca.nomeArquivo}
              </span>
              {!pronta && (
                <span
                  className={cn(
                    peca.estado !== "extraindo" && "text-destructive",
                  )}
                >
                  {ESTADOS_DO_DOCUMENTO[peca.estado]}
                </span>
              )}
            </label>
          </li>
        );
      })}
    </ul>
  );
}
