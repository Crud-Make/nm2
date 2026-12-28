export function LinkDoClickUp({ url }: { url: string }) {
  return (
    <a
      href={url}
      target="_blank"
      rel="noopener noreferrer"
      className="text-[13px] whitespace-nowrap text-primary underline underline-offset-2"
    >
      Abrir no ClickUp
    </a>
  );
}
