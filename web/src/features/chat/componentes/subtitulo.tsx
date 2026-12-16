import { useEquipe, type ConversaChat } from "../api/chat";
import { useDigitando, useOnline } from "../api/presenca";

// "Fulano está digitando…" tem a vez; sem ninguém digitando, a direta diz se o outro está
// online (spec 041, itens 24 e 25; NM ONE ConversaThread.tsx:57-79)
export function Subtitulo({
  conversa,
  euId,
}: {
  conversa: ConversaChat;
  euId: string;
}) {
  const digitando = useDigitando(conversa.id, euId);
  const equipe = useEquipe();
  const online = useOnline();
  if (digitando.length > 0) {
    const nomes = digitando.map(
      (id) =>
        equipe.data?.find((pessoa) => pessoa.id === id)?.nome ?? "Colaborador",
    );
    const verbo = nomes.length > 1 ? "estão" : "está";
    return (
      <p aria-live="polite" className="truncate text-xs text-primary">
        {nomes.join(", ")} {verbo} digitando…
      </p>
    );
  }
  if (conversa.tipo !== "direta" || conversa.outroUsuarioId === undefined)
    return null;
  // carregando ou sem resposta: não afirma nada sobre o outro
  if (online.data === undefined) return null;
  const esta = online.data.has(conversa.outroUsuarioId);
  return (
    <p className="text-xs text-muted-foreground">
      <span
        aria-hidden="true"
        className={
          esta
            ? "mr-1 inline-block h-1.5 w-1.5 rounded-full bg-emerald-600"
            : "hidden"
        }
      />
      {esta ? "Online" : "Offline"}
    </p>
  );
}
