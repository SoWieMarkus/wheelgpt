namespace BlockVote
{
    const string DEFAULT_BLOCK_CATEGORY = "Other";
    const string HUMANIZE_REGEX = "[a-z0-9](?=[A-Z])|[A-Z](?=[A-Z][a-z])|[A-Za-z](?=[0-9])";

    const string NOTIFICATION_TITLE = "WheelGPT Block Vote";
    // Separates the categories in Setting_BlockVote_ExcludedCategories.
    const string CATEGORY_SEPARATOR = "|";

    namespace HTTP
    {
        const string BLOCK_VOTE = "v1/plugin/block-vote";
        const string START_POLL = "v1/plugin/block-vote/polls";
        const string CANCEL_POLL = "v1/plugin/block-vote/cancel";
    }

    const uint LOOP_INTERVAL_MS = 100;
    // To get the current results of the vote from the wheelgpt backend I send requests to the backend in intervals. The duration between these intervals is defined in this constant.
    const uint FETCH_RUNNING_MS = 2000;

    const uint MIN_REQUIRED_POLL_OPTIONS = 2;
    const uint MAX_POLL_OPTIONS = 5;
    const int MIN_VOTE_SECONDS = 15;
    const int MAX_VOTE_SECONDS = 300;
    const int MIN_PREVIEW_SECONDS = 1;
    const int MAX_PREVIEW_SECONDS = 10;

    // UI
    const float WINDOW_WIDTH = 400;
    const float SLIDER_WIDTH = 160;
    const float RESULTS_WIDTH = 340;
    // Marks the block that is on the cursor during a preview (yellow).
    const string PREVIEW_HIGHLIGHT = "\\$ff0";
    // Orange, for error notifications.
    const vec4 ERROR_COLOR = vec4(0.8f, 0.544f, 0.16f, 1.0f);

    namespace Availability
    {
        const string READY = "ready";
        const string MISSING_SCOPE = "missing_scope";
        const string NOT_AFFILIATE = "not_affiliate";
        const string UNAVAILABLE = "unavailable";
        const string INVALID_TOKEN = "invalid_token";
        const string UNREACHABLE = "unreachable";
        const string UNKNOWN = "";

        const dictionary MESSAGES = {
            {INVALID_TOKEN, "WheelGPT does not accept your token. Create a new one on your WheelGPT dashboard and paste it in the plugin settings."},
            {UNREACHABLE, "WheelGPT is not reachable. Check your internet connection or the Backend URL in the plugin settings."},
            {MISSING_SCOPE, "WheelGPT needs permission to create polls. Connect Block Vote on wheelgpt.dev/dashboard."},
            {NOT_AFFILIATE, "Twitch polls are only available for Affiliates and Partners."},
            {UNAVAILABLE, "Block votes are not available on this WheelGPT server."},
            {UNKNOWN, "Checking WheelGPT ..."}
        };
    }

    namespace PollState
    {
        const string RUNNING = "running";
        const string FINISHED = "finished";
        const string CANCELLED = "cancelled";
    }
}
