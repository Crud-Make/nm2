import {
  textoDoErroDeAnexo,
  useApagarAnexo,
  useEnviarAnexo,
  type AnexoTarefa,
} from "../../api/anexos";
import { EscolherArquivo } from "../anexos/escolher-arquivo";

interface Props {
  tarefaId: string;
  anexos: AnexoTarefa[];
  aoMudar: (a: AnexoTarefa[]) => void;
}

// o arquivo sobe para a tarefa na hora e vai no comentário por anexoIds (até 10); tirar apaga
export function AnexosDoRascunho({ tarefaId, anexos, aoMudar }: Props) {
  const enviar = useEnviarAnexo(tarefaId);
  const apagar = useApagarAnexo(tarefaId);
  const tirar = (a: AnexoTarefa) =>
    apagar.mutate(a.id, { onSuccess: () => aoMudar(anexos.filter((x) => x.id !== a.id)) });
  const erro = enviar.error ?? apagar.error;
  return (
    <div className="flex flex-wrap items-center gap-2 text-xs">
      <EscolherArquivo
        rotulo="Anexar arquivo"
        rotuloDoCampo="Arquivo para o comentário"
        enviando={enviar.isPending}
        desligado={anexos.length >= 10}
        aoEscolher={(f) => enviar.mutate(f, { onSuccess: (a) => aoMudar([...anexos, a]) })}
      />
      {anexos.map((a) => (
        <span key={a.id} className="flex items-center gap-1 rounded border px-2 py-0.5">
          {a.nome}
          <button
            type="button"
            className="text-muted-foreground hover:underline"
            aria-label={`Tirar ${a.nome}`}
            disabled={apagar.isPending}
            onClick={() => tirar(a)}
          >
            Tirar
          </button>
        </span>
      ))}
      {erro !== null && (
        <p role="alert" className="w-full text-destructive">
          {textoDoErroDeAnexo(erro, "O arquivo não foi enviado. Tente de novo.")}
        </p>
      )}
    </div>
  );
}
