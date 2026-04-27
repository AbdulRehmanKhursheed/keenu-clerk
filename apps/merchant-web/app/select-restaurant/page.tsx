import { OrganizationList } from "@clerk/nextjs";

export default function SelectRestaurant() {
  return (
    <main className="flex flex-1 items-center justify-center p-10">
      <div className="flex flex-col items-center gap-6">
        <div className="text-center">
          <h1 className="text-2xl font-semibold">Choose a restaurant</h1>
          <p className="mt-1 text-sm text-zinc-600 dark:text-zinc-400">
            Pick a restaurant you belong to, or create a new one.
          </p>
        </div>
        <OrganizationList
          hidePersonal
          afterSelectOrganizationUrl="/dashboard"
          afterCreateOrganizationUrl="/dashboard"
        />
      </div>
    </main>
  );
}
