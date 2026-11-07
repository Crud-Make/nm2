import type { Catalogo } from "../api/catalogo";
import { nosDe, useArvore, type NoTipo } from "../api/clicknm";
import type { Escopo } from "../regra";
import { APLICA_A, opcoesDe } from "../rotulos";
import { Escolha, ErroDoCampo } from "./campo";

interface Props {
  escopo: Escopo;
  fontes: Catalogo["fontes"];
  erro?: string;
  aoMudar: (e: Escopo) => void;
}

// só da regra de tarefa: onde vale e de quem vem o fato (spec 055-E0); não conta no limite de condições
export function EditorDoEscopo({ escopo, fontes, erro, aoMudar }: Props) {
  return (
    <fieldset className="space-y-3">
      <legend className="text-sm font-medium">Onde vale</legend>
      <div className="grid gap-2 sm:grid-cols-2">
        <EscolhaDoNo escopo={escopo} aoMudar={aoMudar} />
        <Escolha
          id="regra-aplica-a"
          rotulo="Aplica a"
          valor={escopo.aplicaA ?? "tarefas"}
          opcoes={opcoesDe(APLICA_A)}
          aoMudar={(aplicaA) => aoMudar({ ...escopo, aplicaA })}
        />
      </div>
      <Fontes escopo={escopo} fontes={fontes} aoMudar={aoMudar} />
      <ErroDoCampo id="regra-escopo-erro">{erro}</ErroDoCampo>
    </fieldset>
  );
}

const TODOS = "todos";

function EscolhaDoNo({ escopo, aoMudar }: Omit<Props, "fontes">) {
  const arvore = useArvore();
  const nos = nosDe(arvore.data ?? []);
  const valor = escopo.noTipo === undefined ? TODOS : `${escopo.noTipo}:${escopo.noId ?? ""}`;
  const mudar = (v: string) => {
    const no = nos.find((n) => `${n.tipo}:${n.id}` === v);
    const resto = { aplicaA: escopo.aplicaA, fontes: escopo.fontes };
    aoMudar(no === undefined ? resto : { ...resto, noTipo: no.tipo, noId: no.id });
  };
  return (
    <div className="space-y-1">
      <Escolha
        id="regra-no"
        rotulo="Espaço, pasta ou lista"
        valor={valor}
        opcoes={[
          [TODOS, "Todos os espaços"],
          ...nos.map((n) => [`${n.tipo}:${n.id}`, rotuloDoNo(n.tipo, n.nome)] as const),
        ]}
        aoMudar={mudar}
      />
      {arvore.isPending && <p className="text-sm text-muted-foreground">Lendo os espaços</p>}
      {arvore.isError && (
        <p className="text-sm text-destructive">Não foi possível ler os espaços e listas.</p>
      )}
    </div>
  );
}

const TIPO_DO_NO: Record<NoTipo, string> = { espaco: "Espaço", pasta: "Pasta", lista: "Lista" };

const rotuloDoNo = (tipo: NoTipo, nome: string) => `${TIPO_DO_NO[tipo]}: ${nome}`;

function Fontes({ escopo, fontes, aoMudar }: Omit<Props, "erro">) {
  const marcadas = escopo.fontes ?? fontes.filter((f) => f.padrao).map((f) => f.chave);
  const alternar = (chave: (typeof marcadas)[number]) =>
    aoMudar({
      ...escopo,
      fontes: marcadas.includes(chave)
        ? marcadas.filter((f) => f !== chave)
        : fontes.map((f) => f.chave).filter((f) => f === chave || marcadas.includes(f)),
    });
  return (
    <fieldset className="space-y-1">
      <legend className="text-sm text-muted-foreground">Quando a mudança vem de</legend>
      <div className="flex flex-wrap gap-x-4 gap-y-1 text-sm">
        {fontes.map((f) => (
          <label key={f.chave} className="flex items-center gap-1.5">
            <input
              type="checkbox"
              checked={marcadas.includes(f.chave)}
              onChange={() => alternar(f.chave)}
            />
            {f.rotulo}
          </label>
        ))}
      </div>
    </fieldset>
  );
}
