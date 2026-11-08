import { useModelosEstrutura } from "../api/estrutura";
import type { DonoTipo } from "../api/tipos";

const DE_CRIAR = { "novo-espaco": "espaco", "nova-pasta": "pasta", "nova-lista": "lista" } as const;

export function tipoCriado(acao: keyof typeof DE_CRIAR): DonoTipo {
  return DE_CRIAR[acao];
}

const NOME = { espaco: "espaço", pasta: "pasta", lista: "lista" } as const;

interface Props {
  tipo: DonoTipo;
  valor: string | undefined;
  aoMudar: (modeloEstruturaId: string | undefined) => void;
}

// "Começar de um template" (055-A2): os templates salvos do mesmo tipo, além do em branco
export function TemplateDoNo({ tipo, valor, aoMudar }: Props) {
  const modelos = useModelosEstrutura(tipo);
  if (modelos.isError) {
    return (
      <p className="text-[13px] text-muted-foreground">
        Não foi possível carregar os templates; dá para criar em branco.
      </p>
    );
  }
  if (modelos.isSuccess && modelos.data.length === 0) {
    return (
      <p className="text-[13px] text-muted-foreground">
        Nenhum template de {NOME[tipo]} salvo; dá para salvar pelo menu Mais na árvore.
      </p>
    );
  }
  return (
    <label className="flex flex-col gap-1 text-sm">
      Começar de um template
      <select
        value={valor ?? ""}
        disabled={modelos.isPending}
        onChange={(e) => aoMudar(e.target.value === "" ? undefined : e.target.value)}
        className="h-9 rounded-md border border-input bg-card px-2 text-sm"
      >
        <option value="">{modelos.isPending ? "Carregando templates…" : "Em branco"}</option>
        {modelos.data?.map((m) => (
          <option key={m.id} value={m.id}>
            {m.nome}
          </option>
        ))}
      </select>
    </label>
  );
}
