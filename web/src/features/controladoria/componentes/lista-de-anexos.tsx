import { useState, type ReactNode } from "react";

import { Button } from "@/ui/button";
import { Carregando, EstadoErro, Esqueleto } from "@/ui/estado";

import { useProcessosDaPasta } from "../api/abas-ligadas";
import { useAnexos, type Anexo } from "../api/anexos";
import { useMoverAnexo } from "../api/pasta-central";
import { CartaoDoAnexo } from "./cartao-do-anexo";
import { EnviarAnexo } from "./enviar-anexo";
import { Icone } from "./icones";

const GRADE = "grid grid-cols-3 gap-2 sm:grid-cols-4 xl:grid-cols-6";

// os documentos da pasta em quadrados com prévia, o último quadrado é o de anexar (Thiago, 14/12)
export function ListaDeAnexos({
  pastaId,
  escanear,
}: {
  pastaId: string;
  // o scanner de features/documentos, montado pela rota com a pasta já escolhida
  escanear?: (aoFechar: () => void) => ReactNode;
}) {
  const anexos = useAnexos(pastaId);
  const [enviando, setEnviando] = useState(false);
  const [escaneando, setEscaneando] = useState(false);
  return (
    <section aria-labelledby="titulo-anexos" className="space-y-2">
      <Cabecalho
        total={anexos.data?.length ?? 0}
        aoEscanear={
          escanear === undefined ? undefined : () => setEscaneando(true)
        }
        aoAnexar={() => setEnviando(true)}
      />
      {escaneando && escanear?.(() => setEscaneando(false))}
      <Conteudo
        pastaId={pastaId}
        anexos={anexos}
        aoAnexar={() => setEnviando(true)}
      />
      {enviando && (
        <EnviarAnexo pastaId={pastaId} aoFechar={() => setEnviando(false)} />
      )}
    </section>
  );
}

function Cabecalho(p: {
  total: number;
  aoEscanear?: () => void;
  aoAnexar: () => void;
}) {
  return (
    <div className="flex items-center justify-between gap-2">
      <h2 id="titulo-anexos" className="text-sm font-semibold">
        Documentos
        {p.total > 0 && (
          <span className="ml-2 text-sm font-normal text-muted-foreground tabular-nums">
            {p.total}
          </span>
        )}
      </h2>
      <span className="flex gap-2">
        {p.aoEscanear !== undefined && (
          <Button variante="contorno" className="h-7 px-2.5 text-xs" onClick={p.aoEscanear}>
            Escanear
          </Button>
        )}
        <Button variante="contorno" className="h-7 px-2.5 text-xs" onClick={p.aoAnexar}>
          <Icone nome="enviar" classe="size-3.5" /> Anexar
        </Button>
      </span>
    </div>
  );
}

function Conteudo({
  pastaId,
  anexos,
  aoAnexar,
}: {
  pastaId: string;
  anexos: ReturnType<typeof useAnexos>;
  aoAnexar: () => void;
}) {
  if (anexos.isPending) {
    return (
      <Carregando rotulo="Carregando anexos">
        <div className={GRADE}>
          {[0, 1, 2, 3].map((n) => (
            <Esqueleto key={n} className="aspect-square" />
          ))}
        </div>
      </Carregando>
    );
  }
  if (anexos.isError) {
    return (
      <EstadoErro
        mensagem="Não foi possível carregar os anexos. Tente de novo."
        aoTentar={() => void anexos.refetch()}
      />
    );
  }
  return <Grade pastaId={pastaId} anexos={anexos.data} aoAnexar={aoAnexar} />;
}

// agrupados por processo, "Sem processo" por último com o quadrado de anexar (spec 077, item 1)
function Grade(p: { pastaId: string; anexos: Anexo[]; aoAnexar: () => void }) {
  const processos = useProcessosDaPasta(p.pastaId);
  const mover = useMoverAnexo(p.pastaId);
  const lista = processos.data ?? [];
  const grupos = [
    ...lista
      .map((pr) => ({
        id: pr.id,
        titulo: pr.numeroCnj,
        itens: p.anexos.filter((a) => a.processoId === pr.id),
      }))
      .filter((g) => g.itens.length > 0),
    {
      id: null,
      titulo: "Sem processo",
      // processo que não veio na lista (de outro contato) também cai aqui
      itens: p.anexos.filter(
        (a) => !lista.some((pr) => pr.id === a.processoId),
      ),
    },
  ];
  const seletor = (a: Anexo) =>
    lista.length > 0 && (
      <select
        aria-label={`Processo de ${a.nome}`}
        value={a.processoId ?? ""}
        disabled={mover.isPending}
        onChange={(e) =>
          mover.mutate({ anexoId: a.id, processoId: e.target.value || null })
        }
        className="w-full rounded-md border bg-background px-1.5 py-1 text-xs"
      >
        <option value="">Sem processo</option>
        {lista.map((pr) => (
          <option key={pr.id} value={pr.id}>
            {pr.numeroCnj}
          </option>
        ))}
      </select>
    );
  return (
    <>
      {mover.isError && (
        <p role="alert" className="text-sm text-destructive">
          Não foi possível mudar o processo do documento. Tente de novo.
        </p>
      )}
      {p.anexos.length === 0 && (
        <p className="text-sm text-muted-foreground">
          Nenhum documento anexado ainda.
        </p>
      )}
      {grupos.map((g) => (
        <div key={g.id ?? "sem"} className="space-y-2">
          {grupos.length > 1 && (
            <h3 className="text-sm font-medium tabular-nums">
              {g.titulo}
              <span className="ml-2 font-normal text-muted-foreground">
                {g.itens.length}
              </span>
            </h3>
          )}
          <ul className={GRADE}>
            {g.itens.map((a) => (
              <CartaoDoAnexo
                key={a.id}
                pastaId={p.pastaId}
                anexo={a}
                processo={seletor(a)}
              />
            ))}
            {g.id === null && (
              <li>
                <button
                  type="button"
                  onClick={p.aoAnexar}
                  className="grid aspect-square w-full place-items-center rounded-lg border border-dashed text-sm text-muted-foreground hover:border-foreground/40 hover:bg-pairar hover:text-foreground"
                >
                  <span className="flex flex-col items-center gap-1.5 px-3 text-center">
                    <Icone nome="mais" classe="size-5" />
                    Anexar documento
                  </span>
                </button>
              </li>
            )}
          </ul>
        </div>
      ))}
    </>
  );
}
