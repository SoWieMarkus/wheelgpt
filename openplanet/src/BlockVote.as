// Block Vote: pick a random editor block, or let Twitch chat vote on the next
// block in a Twitch poll. Rolling and rerolling only happen here; nothing is
// sent to WheelGPT before "Start vote". The windows are in BlockVoteUI.as.

enum BlockVoteAutoSelect
{
    Off,
    WhenIdle,
    Always
}

class BlockEntry
{
    string id;
    string category;
    // Readable name without the category, e.g. "Checkpoint Slope Up".
    string name;
    // Inventory folders, e.g. "Road Tech / Checkpoint".
    string path;

    BlockEntry(const string &in id, const string &in category, const string &in name, const string &in path)
    {
        this.id = id;
        this.category = category;
        this.name = name;
        this.path = path;
    }
}

class VoteOption
{
    string id;
    string name;
    string path;
    int votes = 0;

    VoteOption(const string &in id, const string &in name, const string &in path)
    {
        this.id = id;
        this.name = name;
        this.path = path;
    }
}

namespace BlockVote
{
    // How often the vote is fetched while it runs, and otherwise (status).
    const uint FETCH_RUNNING_MS = 2000;
    const uint FETCH_IDLE_MS = 20000;
    // No input for this long counts as idle (auto-select "When idle").
    const uint IDLE_MS = 1500;

    array<BlockEntry@> palette;
    array<string> categories;
    // Blocks per category, same order as categories.
    array<int> categoryCounts;

    // Candidates rolled locally, not sent yet.
    array<VoteOption@> rolled;

    // ready | missing_scope | not_affiliate | unavailable | invalid_token
    // | unreachable | "" (unknown)
    string status = "";
    // The vote running on the server, mirrored from the API.
    bool running = false;
    int roundId = -1;
    array<VoteOption@> live;
    int totalVotes = 0;
    uint remainingMs = 0;
    uint remainingAt = 0;
    // Length of the running vote, for the time-left bar.
    uint durationMs = 0;
    // The round this session started or saw running: only its result
    // becomes a pending pick.
    int trackedRoundId = -1;

    // The winner, waiting to be put on the cursor.
    VoteOption@ pending = null;
    // Share of the votes the winner got, 0..1, or -1 if nobody voted.
    float winnerShare = -1;
    // The block chat won last. Kept after it was selected, so the streamer
    // can select it again after picking another block by accident.
    VoteOption@ lastWinner = null;

    // Preview: the slots still to show and the one on the cursor now.
    array<int> previewQueue;
    int previewIndex = -1;
    bool previewRunning = false;
    // Ends the block shown now early, set by a new preview or "Stop preview".
    bool previewSkip = false;

    bool busy = false;
    bool fetchNow = true;
    vec2 lastMouse;
    uint lastInput = 0;

    CGameCtnEditorFree@ GetEditor()
    {
        return cast<CGameCtnEditorFree>(GetApp().Editor);
    }

    CGameEditorPluginMapMapType@ GetMapType()
    {
        auto editor = GetEditor();
        if (editor is null) return null;
        return editor.PluginMapType;
    }

    bool InEditor()
    {
        return Setting_BlockVote_Enabled && GetMapType() !is null;
    }

    bool IsUpper(uint8 c) { return c >= 0x41 && c <= 0x5A; }
    bool IsLower(uint8 c) { return c >= 0x61 && c <= 0x7A; }
    bool IsDigit(uint8 c) { return c >= 0x30 && c <= 0x39; }

    // "CheckpointSlope2Up" -> "Checkpoint Slope 2 Up", "GTCurve" -> "GT Curve".
    string Humanize(const string &in raw)
    {
        string text = raw.Replace("_", " ");
        int n = int(text.Length);
        string result = "";
        for (int i = 0; i < n; i++)
        {
            uint8 c = text[i];
            if (i > 0)
            {
                uint8 p = text[i - 1];
                bool nextLower = i + 1 < n && IsLower(text[i + 1]);
                bool split = (IsUpper(c) && (IsLower(p) || IsDigit(p)))
                    || (IsUpper(c) && IsUpper(p) && nextLower)
                    || (IsDigit(c) && (IsUpper(p) || IsLower(p)));
                if (split && p != 0x20) result += " ";
            }
            result += text.SubStr(i, 1);
        }
        return result;
    }

    array<string> Folders(const string &in page)
    {
        auto parts = page.Replace("\\", "/").Split("/");
        array<string> folders;
        for (uint i = 0; i < parts.Length; i++)
        {
            if (parts[i].Length > 0) folders.InsertLast(parts[i]);
        }
        return folders;
    }

    // The first folder of the inventory page, e.g. "RoadTech".
    string CategoryOf(const array<string> &in folders)
    {
        return folders.Length > 0 ? folders[0] : "Other";
    }

    string PathOf(const array<string> &in folders)
    {
        array<string> readable;
        for (uint i = 0; i < folders.Length; i++) readable.InsertLast(Humanize(folders[i]));
        return Text::Join(readable, " / ");
    }

    // Block ids repeat their category ("RoadTechCheckpoint"); the path shows it already.
    string NameOf(const string &in id, const string &in category)
    {
        string rest = id;
        if (id.Length > category.Length && id.StartsWith(category)) rest = id.SubStr(category.Length);
        return Humanize(rest);
    }

    BlockEntry@ FindBlock(const string &in id)
    {
        for (uint i = 0; i < palette.Length; i++)
        {
            if (palette[i].id == id) return palette[i];
        }
        return null;
    }

    VoteOption@ OptionFor(BlockEntry@ b)
    {
        return VoteOption(b.id, b.name, b.path);
    }

    void LoadPalette()
    {
        palette.RemoveRange(0, palette.Length);
        categories.RemoveRange(0, categories.Length);
        categoryCounts.RemoveRange(0, categoryCounts.Length);
        auto mapType = GetMapType();
        if (mapType is null) return;
        uint withoutPage = 0;
        for (uint i = 0; i < mapType.BlockModels.Length; i++)
        {
            auto info = mapType.BlockModels[i];
            if (info is null) continue;
            string page = info.PageName;
            // Blocks without an inventory page are internal (pillars, ...).
            if (page.Length == 0)
            {
                withoutPage++;
                continue;
            }
            auto folders = Folders(page);
            string category = CategoryOf(folders);
            string id = info.Name;
            palette.InsertLast(BlockEntry(id, category, NameOf(id, category), PathOf(folders)));
            if (categories.Find(category) < 0) categories.InsertLast(category);
        }
        categories.SortAsc();
        categoryCounts.Resize(categories.Length);
        for (uint i = 0; i < categoryCounts.Length; i++) categoryCounts[i] = 0;
        for (uint i = 0; i < palette.Length; i++)
        {
            categoryCounts[categories.Find(palette[i].category)]++;
        }
        DebugPrint("Block Vote: loaded " + palette.Length + " blocks in " + categories.Length + " categories ("
            + mapType.BlockModels.Length + " block models, " + withoutPage + " without inventory page).");
    }

    // The excluded categories, kept in memory: the setting string is only
    // split again after it changed (SaveExcluded, OnSettingsChanged).
    array<string> excludedCache;
    bool excludedLoaded = false;

    array<string>@ Excluded()
    {
        if (!excludedLoaded)
        {
            excludedCache.RemoveRange(0, excludedCache.Length);
            auto list = Setting_BlockVote_ExcludedCategories.Split("|");
            for (uint i = 0; i < list.Length; i++)
            {
                if (list[i].Length > 0) excludedCache.InsertLast(list[i]);
            }
            excludedLoaded = true;
        }
        return excludedCache;
    }

    void SaveExcluded(const array<string> &in list)
    {
        Setting_BlockVote_ExcludedCategories = Text::Join(list, "|");
        excludedLoaded = false;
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
        SaveExcluded(list);
    }

    void SetAllExcluded(bool excluded)
    {
        array<string> list;
        if (excluded) list = categories;
        SaveExcluded(list);
    }

    int AllowedBlockCount()
    {
        int count = 0;
        for (uint i = 0; i < categories.Length; i++)
        {
            if (!IsExcluded(categories[i])) count += categoryCounts[i];
        }
        return count;
    }

    // A random block of an allowed category that is not in taken.
    BlockEntry@ RandomBlock(const array<string> &in taken)
    {
        auto excluded = Excluded();
        array<BlockEntry@> pool;
        for (uint i = 0; i < palette.Length; i++)
        {
            auto b = palette[i];
            if (excluded.Find(b.category) >= 0 || taken.Find(b.id) >= 0) continue;
            pool.InsertLast(b);
        }
        if (pool.Length == 0) return null;
        return pool[Math::Rand(0, pool.Length)];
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
        // Setting PlaceMode while already in a block mode cycles the editor
        // through Block -> Ghost -> Free, like clicking the mode button again.
        // Keep the mode the streamer chose; only leave item/macroblock/... modes.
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

    // The last block "Random block" put on the cursor, shown in the window.
    BlockEntry@ lastRandom = null;

    void PickRandomBlock()
    {
        array<string> none;
        auto b = RandomBlock(none);
        if (b is null)
        {
            UI::ShowNotification("WheelGPT Block Vote", "No blocks left, allow more categories.");
            return;
        }
        if (SetCursor(b.id)) @lastRandom = b;
    }

    array<string> RolledIds()
    {
        array<string> ids;
        for (uint i = 0; i < rolled.Length; i++) ids.InsertLast(rolled[i].id);
        return ids;
    }

    void RollAll()
    {
        rolled.RemoveRange(0, rolled.Length);
        previewQueue.RemoveRange(0, previewQueue.Length);
        for (int i = 0; i < Setting_BlockVote_Options; i++)
        {
            auto b = RandomBlock(RolledIds());
            if (b is null) break;
            rolled.InsertLast(OptionFor(b));
        }
        if (rolled.Length < 2)
        {
            UI::ShowNotification("WheelGPT Block Vote", "Not enough blocks, allow more categories.");
        }
        if (Setting_BlockVote_AutoPreshow) PreviewAll();
    }

    void RerollSlot(uint slot)
    {
        if (slot >= rolled.Length) return;
        auto b = RandomBlock(RolledIds());
        if (b is null)
        {
            UI::ShowNotification("WheelGPT Block Vote", "No other blocks left, allow more categories.");
            return;
        }
        @rolled[slot] = OptionFor(b);
        // A manual reroll puts the new block on the cursor right away, ahead
        // of a running preview.
        int queued = previewQueue.Find(slot);
        if (queued >= 0) previewQueue.RemoveAt(queued);
        SetCursor(b.id);
        if (previewRunning) previewIndex = slot;
    }

    void ClearRolled()
    {
        rolled.RemoveRange(0, rolled.Length);
        previewQueue.RemoveRange(0, previewQueue.Length);
    }

    // The blocks the preview shows: the vote's options while it runs,
    // otherwise the rolled candidates.
    array<VoteOption@>@ PreviewOptions()
    {
        if (running) return live;
        return rolled;
    }

    void StartPreview()
    {
        if (!previewRunning) startnew(PreviewLoop);
    }

    // Puts one candidate on the cursor for the preview time. Replaces a
    // preview that is running, also "Preview all".
    void PreviewSlot(uint slot)
    {
        if (slot >= PreviewOptions().Length) return;
        previewQueue.RemoveRange(0, previewQueue.Length);
        previewQueue.InsertLast(slot);
        previewSkip = previewRunning;
        StartPreview();
    }

    void PreviewAll()
    {
        previewQueue.RemoveRange(0, previewQueue.Length);
        for (uint i = 0; i < PreviewOptions().Length; i++) previewQueue.InsertLast(i);
        StartPreview();
    }

    void StopPreview()
    {
        previewQueue.RemoveRange(0, previewQueue.Length);
        previewSkip = previewRunning;
    }

    void PreviewLoop()
    {
        previewRunning = true;
        while (previewQueue.Length > 0)
        {
            int slot = previewQueue[0];
            previewQueue.RemoveAt(0);
            // Looked up each time: the live options are replaced on every fetch.
            auto options = PreviewOptions();
            if (slot < 0 || uint(slot) >= options.Length) continue;
            previewIndex = slot;
            previewSkip = false;
            SetCursor(options[slot].id);
            // Wait frame by frame, so a new preview can cut this one short.
            uint until = Time::Now + uint(Setting_BlockVote_PreshowSeconds) * 1000;
            while (Time::Now < until && !previewSkip) yield();
        }
        previewSkip = false;
        previewIndex = -1;
        previewRunning = false;
    }

    void ApplyRound(Json::Value@ round)
    {
        if (round is null || round.GetType() != Json::Type::Object)
        {
            running = false;
            return;
        }
        int id = round["id"];
        string state = round["state"];
        live.RemoveRange(0, live.Length);
        auto options = round["options"];
        for (uint i = 0; i < options.Length; i++)
        {
            string optionId = options[i]["id"];
            string name = options[i]["name"];
            auto b = FindBlock(optionId);
            auto o = VoteOption(optionId, name, b is null ? "" : b.path);
            o.votes = options[i]["votes"];
            live.InsertLast(o);
        }
        totalVotes = round["totalVotes"];
        remainingMs = uint(int(round["remainingMs"]));
        remainingAt = Time::Now;
        if (id != roundId || remainingMs > durationMs) durationMs = remainingMs;
        roundId = id;
        running = state == "running";

        if (running)
        {
            trackedRoundId = id;
            return;
        }
        if (id != trackedRoundId) return;
        trackedRoundId = -1;
        if (state == "finished" && round.HasKey("winner"))
        {
            int winner = round["winner"];
            if (winner >= 0 && uint(winner) < live.Length)
            {
                @pending = live[winner];
                @lastWinner = pending;
                winnerShare = totalVotes > 0 ? float(pending.votes) / float(totalVotes) : -1.0f;
                UI::ShowNotification("WheelGPT Block Vote", "Chat picked: " + pending.name);
            }
        }
        else if (state == "cancelled")
        {
            UI::ShowNotification("WheelGPT Block Vote", "The vote was cancelled.");
        }
    }

    void Fetch()
    {
        if (Settings_Token.Length == 0)
        {
            status = "";
            return;
        }
        auto res = RequestJsonAsync(Net::HttpMethod::Get, "v1/plugin/block-vote");
        if (res.code == 401)
        {
            status = "invalid_token";
            return;
        }
        if (res.code == 0)
        {
            status = "unreachable";
            return;
        }
        if (!res.Success() || res.body is null)
        {
            DebugPrint("Block Vote: fetch failed (" + res.code + ").");
            return;
        }
        string st = res.body["status"];
        status = st;
        if (res.body.HasKey("round")) ApplyRound(res.body["round"]);
        else running = false;
    }

    void StartVote()
    {
        if (busy || rolled.Length < 2) return;
        busy = true;
        Json::Value body = Json::Object();
        Json::Value options = Json::Array();
        for (uint i = 0; i < rolled.Length; i++)
        {
            Json::Value o = Json::Object();
            o["id"] = rolled[i].id;
            o["name"] = rolled[i].name;
            options.Add(o);
        }
        body["options"] = options;
        body["durationSeconds"] = Setting_BlockVote_Duration;
        auto res = RequestJsonAsync(Net::HttpMethod::Post, "v1/plugin/block-vote/rounds", body);
        busy = false;
        if (!res.Success())
        {
            UI::ShowNotification(Icons::ExclamationTriangle + " WheelGPT Block Vote", res.Detail(), UI::HSV(.1, .8, .8), 8000);
            fetchNow = true;
            return;
        }
        // A new vote replaces a pick that was never applied, and the last
        // winner: F6 and "Select" wait for the new result.
        @pending = null;
        @lastWinner = null;
        StopPreview();
        ClearRolled();
        ApplyRound(res.body);
    }

    void CancelVote()
    {
        if (busy) return;
        busy = true;
        auto res = RequestJsonAsync(Net::HttpMethod::Post, "v1/plugin/block-vote/cancel");
        busy = false;
        if (!res.Success() && res.code != 404)
        {
            UI::ShowNotification(Icons::ExclamationTriangle + " WheelGPT Block Vote", res.Detail(), UI::HSV(.1, .8, .8));
        }
        fetchNow = true;
    }

    void ApplyPending()
    {
        if (pending is null) return;
        if (SetCursor(pending.id))
        {
            UI::ShowNotification("WheelGPT Block Vote", "Selected the block chat picked: " + pending.name);
            @pending = null;
        }
    }

    // Puts the last winner on the cursor again.
    void SelectLastWinner()
    {
        if (lastWinner is null) return;
        SetCursor(lastWinner.id);
    }

    void DismissPending()
    {
        @pending = null;
    }

    // Safe to switch the cursor block: placing, not dragging, not testing,
    // no input for a moment.
    bool IsEditorIdle()
    {
        auto mapType = GetMapType();
        if (mapType is null || mapType.IsTesting) return false;
        if (mapType.EditMode != CGameEditorPluginMap::EditMode::Place) return false;
        switch (mapType.PlaceMode)
        {
            case CGameEditorPluginMap::EPlaceMode::Block:
            case CGameEditorPluginMap::EPlaceMode::GhostBlock:
            case CGameEditorPluginMap::EPlaceMode::FreeBlock:
            case CGameEditorPluginMap::EPlaceMode::Item:
            case CGameEditorPluginMap::EPlaceMode::Macroblock:
            case CGameEditorPluginMap::EPlaceMode::FreeMacroblock:
                break;
            default:
                return false;
        }
        if (UI::IsMouseDown(UI::MouseButton::Left) || UI::IsMouseDown(UI::MouseButton::Right)) return false;
        return Time::Now - lastInput >= IDLE_MS;
    }

    void TryAutoApply()
    {
        if (pending is null || previewRunning) return;
        if (Setting_BlockVote_AutoSelect == BlockVoteAutoSelect::Always
            || (Setting_BlockVote_AutoSelect == BlockVoteAutoSelect::WhenIdle && IsEditorIdle()))
        {
            ApplyPending();
        }
    }

    void Loop()
    {
        uint lastFetch = 0;
        bool wasInEditor = false;
        while (true)
        {
            sleep(100);
            if (!InEditor())
            {
                wasInEditor = false;
                continue;
            }
            // The blocks depend on the map (environment, custom blocks): load
            // them anew on every visit to the editor, not just once. Rolled
            // candidates of the previous map may not exist in this one.
            if (!wasInEditor)
            {
                wasInEditor = true;
                StopPreview();
                ClearRolled();
                @lastRandom = null;
                LoadPalette();
            }
            else if (palette.Length == 0)
            {
                LoadPalette();
            }

            uint interval = running ? FETCH_RUNNING_MS : FETCH_IDLE_MS;
            if (fetchNow || Time::Now - lastFetch >= interval)
            {
                fetchNow = false;
                lastFetch = Time::Now;
                Fetch();
            }
            TryAutoApply();
        }
    }

    void TrackInput()
    {
        vec2 mouse = UI::GetMousePos();
        if (mouse.x != lastMouse.x || mouse.y != lastMouse.y
            || UI::IsMouseDown(UI::MouseButton::Left) || UI::IsMouseDown(UI::MouseButton::Right))
        {
            lastInput = Time::Now;
        }
        lastMouse = mouse;
    }

    UI::InputBlocking OnKey(bool down, VirtualKey key)
    {
        lastInput = Time::Now;
        if (down && key == Setting_BlockVote_ApplyKey && InEditor())
        {
            // Selects the pending winner, or the last one again.
            if (pending !is null) ApplyPending();
            else if (lastWinner !is null) SelectLastWinner();
            else return UI::InputBlocking::DoNothing;
            return UI::InputBlocking::Block;
        }
        return UI::InputBlocking::DoNothing;
    }

    bool IsReady()
    {
        return Settings_Token.Length > 0 && status == "ready";
    }

    string StatusMessage()
    {
        if (Settings_Token.Length == 0) return "Set your WheelGPT token in the plugin settings to start votes.";
        if (status == "invalid_token") return "WheelGPT does not accept your token. Create a new one on your WheelGPT dashboard and paste it in the plugin settings.";
        if (status == "unreachable") return "WheelGPT is not reachable. Check your internet connection or the Backend URL in the plugin settings.";
        if (status == "missing_scope") return "WheelGPT needs permission to create polls. Connect Block Vote on wheelgpt.dev/dashboard.";
        if (status == "not_affiliate") return "Twitch polls are only available for Affiliates and Partners.";
        if (status == "unavailable") return "Block votes are not available on this WheelGPT server.";
        if (status == "") return "Checking WheelGPT ...";
        return "";
    }

    uint RemainingSeconds()
    {
        uint elapsed = Time::Now - remainingAt;
        if (elapsed >= remainingMs) return 0;
        return (remainingMs - elapsed + 999) / 1000;
    }

    // Time left of the running vote, 1 at the start, 0 at the end.
    float RemainingFraction()
    {
        if (durationMs == 0) return 0;
        uint elapsed = Time::Now - remainingAt;
        if (elapsed >= remainingMs) return 0;
        return float(remainingMs - elapsed) / float(durationMs);
    }

    string KeyName()
    {
        return tostring(Setting_BlockVote_ApplyKey);
    }

    string AutoSelectHint()
    {
        switch (Setting_BlockVote_AutoSelect)
        {
            case BlockVoteAutoSelect::WhenIdle: return "Selected automatically when you stop moving, or press " + KeyName() + ".";
            case BlockVoteAutoSelect::Always: return "Selected right away.";
        }
        return "Press " + KeyName() + " to select it.";
    }
}
