// Migrates one database the way Node's DatabaseService.initialize() does
// (createTables + ensureGalleryCacheReady, then MemoryService.initialize's
// tables), without starting the sleep and local-embedding services: the
// schema golden (G18b, memory tables G18c).
//   npx tsx server-go/scripts/node-schema.mts <db>
import { DatabaseService } from '../../../apps/server/src/db/database-sqlite';
import { memoryService } from '../../../apps/server/src/memory/memory-service';

let memory: Promise<void> = Promise.resolve();
(DatabaseService.prototype as any).initializeMemoryAndEmbeddings = (sqlite: unknown) => {
    memory = memoryService.initialize(sqlite as never);
};
const service = new DatabaseService();
(service as any).dbPath = process.argv[2];
await service.initialize();
await memory;
(service as any).sqlite.close();
process.exit(0);
