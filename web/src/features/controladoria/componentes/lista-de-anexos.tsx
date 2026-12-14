import { useState, type ReactNode } from "react";

import { Button } from "@/ui/button";
import { Carregando, EstadoErro, Esqueleto } from "@/ui/estado";

import { useAnexos, type Anexo } from "../api/anexos";
import { CartaoDoAnexo } from "./cartao-do-anexo";
import { EnviarAnexo } from "./enviar-anexo";
import { Icone } from "./icones";

const GRADE = "grid grid-cols-2 gap-3 sm:grid-cols-3 xl:grid-cols-4";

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
    <section aria-labelledby="titulo-anexos" className="space-y-3">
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
      <h2 id="titulo-anexos" className="text-base font-semibold">
        Documentos
        {p.total > 0 && (
          <span className="ml-2 text-sm font-normal text-muted-foreground tabular-nums">
            {p.total}
          </span>
        )}
      </h2>
      <span className="flex gap-2">
        {p.aoEscanear !== undefined && (
          <Button variante="contorno" className="h-8" onClick={p.aoEscanear}>
            Escanear
          </Button>
        )}
        <Button variante="contorno" className="h-8" onClick={p.aoAnexar}>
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

function Grade(p: { pastaId: string; anexos: Anexo[]; aoAnexar: () => void }) {
  return (
    <>
      {p.anexos.length === 0 && (
        <p className="text-sm text-muted-foreground">
          Nenhum documento anexado ainda.
        </p>
      )}
      <ul className={GRADE}>
        {p.anexos.map((a) => (
          <CartaoDoAnexo key={a.id} pastaId={p.pastaId} anexo={a} />
        ))}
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
      </ul>
    </>
  );
}
