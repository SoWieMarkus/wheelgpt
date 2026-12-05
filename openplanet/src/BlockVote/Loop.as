namespace BlockVote
{
    // Used by every part of Block Vote.
    const string NOTIFICATION_TITLE = "WheelGPT Block Vote";
    // Orange, for error notifications.
    const vec4 ERROR_COLOR = vec4(0.8f, 0.544f, 0.16f, 1.0f);

    const uint LOOP_INTERVAL_MS = 100;
    // To get the current results of the vote from the wheelgpt backend I send requests to the backend in intervals. The duration between these intervals is defined in this constant.
    const uint FETCH_RUNNING_MS = 2000;

    void Loop()
    {
        uint lastFetch = 0;
        bool wasInEditor = false;
        while (true)
        {
            sleep(LOOP_INTERVAL_MS);
            // This part of the plugin is only active if the user is in the editor.
            if (!Editor::IsOpen())
            {
                wasInEditor = false;
                continue;
            }

            // With the new environments that trackmania added - idk some time ago :D  - we now need to recheck and reload all the possible blocks whenever we enter the editor again.
            // This is needed because not every environment contains the same blocks. So if the user was building a stadium map, closes the editor, and then opens a the editor with the canyon environment, some blocks may not exist anymor and vice versa obv.
            if (!wasInEditor)
            {
                wasInEditor = true;
                // Status, and a vote that may already run (plugin reloaded).
                Poll::fetchNow = true;
                Preview::Stop();
                Candidates::Clear();
                @Inventory::lastRandom = null;
                // A vote that ended while the streamer was away is dropped, so its winner does not land in another map.
                @Poll::current = null;
                @Winner::pending = null;
                @Winner::last = null;
                Inventory::Load();
            }
            else if (Inventory::blocks.Length == 0)
            {
                Inventory::Load();
            }

            if (Poll::IsRunning() && Time::Now - lastFetch >= FETCH_RUNNING_MS)
            {
                Poll::fetchNow = true;
            }

            if (Poll::fetchNow)
            {
                Poll::fetchNow = false;
                lastFetch = Time::Now;
                Poll::Fetch();
            }
            Winner::TryAutoApply();
        }
    }
}
