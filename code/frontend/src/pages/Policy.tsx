import PolicyPage from "../components/PolicyPage";
import PublicShell from "../components/PublicShell";

/** One of the four policy pages: words only, no picture. */
export default function Policy({ name }: { name: string }) {
  return (
    <PublicShell>
      <PolicyPage name={name} />
    </PublicShell>
  );
}
