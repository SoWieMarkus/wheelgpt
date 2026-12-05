namespace BlockVote
{
    const string HUMANIZE_REGEX = "[a-z0-9](?=[A-Z])|[A-Z](?=[A-Z][a-z])|[A-Za-z](?=[0-9])";

    // "CheckpointSlope2Up" -> "Checkpoint Slope 2 Up", "GTCurve" -> "GT Curve".
    string Humanize(const string &in raw)
    {
        return Regex::Replace(raw.Replace("_", " "), HUMANIZE_REGEX, "$& ");
    }

    namespace Editor
    {
        CGameEditorPluginMapMapType@ GetMapType()
        {
            auto editor = cast<CGameCtnEditorFree>(GetApp().Editor);
            if (editor is null) return null;
            return editor.PluginMapType;
        }

        bool IsOpen()
        {
            return Setting_BlockVote_Enabled && GetMapType() !is null;
        }

        // Puts a block on the editor cursor.
        bool SetCursor(const string &in id)
        {
            auto mapType = GetMapType();
            if (mapType is null) return false;
            auto info = mapType.GetBlockModelFromName(id);
            if (info is null)
            {
                DebugPrint("Block Vote: block " + id + " not found.");
                return false;
            }

            // To select a block, the editor must be in a block placement mode. So I am setting this here manually while preserving the current place mode if any.
            switch (mapType.PlaceMode)
            {
                case CGameEditorPluginMap::EPlaceMode::Block:
                case CGameEditorPluginMap::EPlaceMode::GhostBlock:
                case CGameEditorPluginMap::EPlaceMode::FreeBlock:
                    break;
                default:
                    mapType.PlaceMode = CGameEditorPluginMap::EPlaceMode::Block;
            }
            @mapType.CursorBlockModel = info;
            return true;
        }
    }

    namespace Inventory
    {
        const string DEFAULT_BLOCK_CATEGORY = "Other";

        class Block
        {
            string id;
            // The category the blocks belongs to. The user can include/exclude blocks per category over the settings.
            string category;
            string name;

            // From the block id and its inventory page, e.g. "RoadTech/Checkpoint".
            Block(const string &in id, const string &in page)
            {
                this.id = id;
                array<string> folders;

                auto parts = page.Replace("\\", "/").Split("/");
                // Filter out empty parts of the path (if any)
                for (uint i = 0; i < parts.Length; i++)
                {
                    if (parts[i].Length == 0) continue;
                    folders.InsertLast(parts[i]);
                }
                // The category of the block is the first folder in its path (like the top-level folder in the inventory)
                this.category = folders.Length > 0 ? folders[0] : DEFAULT_BLOCK_CATEGORY;

                // Readable name without the category, e.g. "Checkpoint Slope Up". Otherwise it would be some weird PascalCase representation. Since I couldn't figure out how to display the actual Icon of a Block in the UI, I want it be at least a little bit more readable :D
                string rest = id;
                if (id.Length > this.category.Length && id.StartsWith(this.category)) rest = id.SubStr(this.category.Length);
                this.name = Humanize(rest);
            }

            BlockVote::Poll::Option@ ToOption()
            {
                return BlockVote::Poll::Option(id, name, Humanize(category));
            }
        }

        array<Block@> blocks;
        array<string> categories;

        Block@ Find(const string &in id)
        {
            for (uint i = 0; i < blocks.Length; i++)
            {
                if (blocks[i].id == id) return blocks[i];
            }
            return null;
        }

        void Load()
        {
            blocks.RemoveRange(0, blocks.Length);
            categories.RemoveRange(0, categories.Length);
            auto mapType = Editor::GetMapType();
            if (mapType is null) return;
            for (uint i = 0; i < mapType.BlockModels.Length; i++)
            {
                auto info = mapType.BlockModels[i];
                if (info is null) continue;
                string page = info.PageName;
                if (page.Length == 0) continue;
                auto b = Block(info.Name, page);
                blocks.InsertLast(b);
                if (categories.Find(b.category) < 0) categories.InsertLast(b.category);
            }
            categories.SortAsc();
            // While the editor loads there are no blocks yet and Loop calls this again every interval: only log the load that found some.
            if (blocks.Length > 0) DebugPrint("Block Vote: loaded " + blocks.Length + " blocks in " + categories.Length + " categories.");
        }

        // A random block of an allowed category that is not in taken.
        Block@ Random(const array<string> &in taken)
        {
            auto excluded = Categories::Excluded();
            array<Block@> pool;
            for (uint i = 0; i < blocks.Length; i++)
            {
                auto b = blocks[i];
                if (excluded.Find(b.category) >= 0 || taken.Find(b.id) >= 0) continue;
                pool.InsertLast(b);
            }
            if (pool.Length == 0) return null;
            return pool[Math::Rand(0, pool.Length)];
        }

        // The last block "Random block" put on the cursor, shown in the window.
        Block@ lastRandom = null;

        void PickRandom()
        {
            array<string> none;
            auto b = Random(none);
            if (b is null)
            {
                UI::ShowNotification(NOTIFICATION_TITLE, "No blocks left, allow more categories.");
                return;
            }
            if (Editor::SetCursor(b.id)) @lastRandom = b;
        }
    }

    namespace Categories
    {
        // Separates the categories in Setting_BlockVote_ExcludedCategories.
        const string CATEGORY_SEPARATOR = "|";

        array<string>@ Excluded()
        {
            return Setting_BlockVote_ExcludedCategories.Split(CATEGORY_SEPARATOR);
        }

        bool IsExcluded(const string &in category)
        {
            return Excluded().Find(category) >= 0;
        }

        void SetExcluded(const string &in category, bool excluded)
        {
            array<string> list = Excluded();
            int at = list.Find(category);
            if (excluded && at < 0) list.InsertLast(category);
            if (!excluded && at >= 0) list.RemoveAt(at);
            // An empty setting splits into [""]; drop it so the setting has no leading separator.
            int empty = list.Find("");
            if (empty >= 0) list.RemoveAt(empty);
            Setting_BlockVote_ExcludedCategories = Text::Join(list, CATEGORY_SEPARATOR);
        }

        void SetAllExcluded(bool excluded)
        {
            Setting_BlockVote_ExcludedCategories = excluded ? Text::Join(Inventory::categories, CATEGORY_SEPARATOR) : "";
        }
    }
}
