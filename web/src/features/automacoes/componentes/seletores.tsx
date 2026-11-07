import { AVISO_SEM_NO } from "../api/catalogo";
import {
  nosDe,
  pastasDeSprints,
  useArvore,
  useEquipe,
  useStatusDoNo,
  useTagsDoEspaco,
} from "../api/clicknm";
import type { Escopo } from "../regra";
import { Escolha } from "./campo";

// os seletores que leem o ClickNM: status do nó, pessoas da equipe, tags do espaço e listas da árvore

export interface PropsDoSeletor {
  id: string;
  rotulo: string;
  valor: string;
  aoMudar: (v: string) => void;
}

interface Lido {
  isPending: boolean;
  isError: boolean;
}

function Aviso({ consulta, oQue }: { consulta: Lido; oQue: string }) {
  if (!consulta.isError) return null;
  return <p className="text-sm text-destructive">Não foi possível ler {oQue}.</p>;
}

// sem nó, status e tag não têm de onde listar: o aviso fica no lugar do seletor e a validação barra o salvar
function SemNo(p: PropsDoSeletor) {
  return (
    <p id={p.id} className="text-sm text-muted-foreground">
      {AVISO_SEM_NO}
    </p>
  );
}

export function SeletorDeStatus(p: PropsDoSeletor & { escopo: Escopo }) {
  const status = useStatusDoNo(p.escopo.noTipo, p.escopo.noId);
  if (p.escopo.noId === undefined) return <SemNo {...p} />;
  return (
    <div className="space-y-1">
      <Escolha
        id={p.id}
        rotulo={p.rotulo}
        valor={p.valor}
        vazio={status.isPending ? "Lendo os status" : "Escolha o status"}
        opcoes={(status.data ?? []).map((s) => [s.id, s.nome] as const)}
        aoMudar={p.aoMudar}
      />
      <Aviso consulta={status} oQue="os status" />
    </div>
  );
}

export function SeletorDePessoa(p: PropsDoSeletor) {
  const equipe = useEquipe();
  return (
    <div className="space-y-1">
      <Escolha
        id={p.id}
        rotulo={p.rotulo}
        valor={p.valor}
        vazio={equipe.isPending ? "Lendo a equipe" : "Escolha a pessoa"}
        opcoes={(equipe.data ?? []).map((u) => [u.id, u.nome] as const)}
        aoMudar={p.aoMudar}
      />
      <Aviso consulta={equipe} oQue="a equipe" />
    </div>
  );
}

export function SeletorDeTag(p: PropsDoSeletor & { escopo: Escopo }) {
  const arvore = useArvore();
  const espacoId = nosDe(arvore.data ?? []).find((n) => n.id === p.escopo.noId)?.espacoId;
  const tags = useTagsDoEspaco(espacoId);
  if (p.escopo.noId === undefined) return <SemNo {...p} />;
  return (
    <div className="space-y-1">
      <Escolha
        id={p.id}
        rotulo={p.rotulo}
        valor={p.valor}
        vazio={tags.isSuccess ? "Escolha a tag" : "Lendo as tags"}
        opcoes={(tags.data ?? []).map((t) => [t.id, t.nome] as const)}
        aoMudar={p.aoMudar}
      />
      <Aviso consulta={tags} oQue="as tags" />
    </div>
  );
}

export function SeletorDeLista(p: PropsDoSeletor) {
  const arvore = useArvore();
  const listas = nosDe(arvore.data ?? []).filter((n) => n.tipo === "lista");
  return (
    <div className="space-y-1">
      <Escolha
        id={p.id}
        rotulo={p.rotulo}
        valor={p.valor}
        vazio={arvore.isPending ? "Lendo as listas" : "Escolha a lista"}
        opcoes={listas.map((l) => [l.id, l.nome] as const)}
        aoMudar={p.aoMudar}
      />
      <Aviso consulta={arvore} oQue="as listas" />
    </div>
  );
}

export function SeletorDePastaDeSprints(p: PropsDoSeletor) {
  const arvore = useArvore();
  const pastas = pastasDeSprints(arvore.data ?? []);
  const vazio = arvore.isPending
    ? "Lendo as pastas"
    : pastas.length === 0
      ? "Nenhum espaço com Sprints ativadas"
      : "Escolha a pasta de sprints";
  return (
    <div className="space-y-1">
      <Escolha
        id={p.id}
        rotulo={p.rotulo}
        valor={p.valor}
        vazio={vazio}
        opcoes={pastas.map((x) => [x.id, x.nome] as const)}
        aoMudar={p.aoMudar}
      />
      <Aviso consulta={arvore} oQue="as pastas" />
    </div>
  );
}

export function SeletorDePessoas(p: {
  rotulo: string;
  valor: string[];
  invalido: boolean;
  idDoErro: string;
  aoMudar: (v: string[]) => void;
}) {
  const equipe = useEquipe();
  const lista = equipe.data ?? [];
  const alternar = (id: string) =>
    p.aoMudar(p.valor.includes(id) ? p.valor.filter((x) => x !== id) : [...p.valor, id]);
  return (
    <fieldset
      className="space-y-1"
      aria-invalid={p.invalido}
      aria-describedby={p.invalido ? p.idDoErro : undefined}
    >
      <legend className="text-sm text-muted-foreground">{p.rotulo}</legend>
      {equipe.isPending && <p className="text-sm text-muted-foreground">Lendo a equipe</p>}
      <Aviso consulta={equipe} oQue="a equipe" />
      <div className="flex flex-wrap gap-x-4 gap-y-1 text-sm">
        {lista.map((u) => (
          <label key={u.id} className="flex items-center gap-1.5">
            <input
              type="checkbox"
              checked={p.valor.includes(u.id)}
              onChange={() => alternar(u.id)}
            />
            {u.nome}
          </label>
        ))}
      </div>
    </fieldset>
  );
}
