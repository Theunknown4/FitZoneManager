import 'package:material_ui/material_ui.dart';
import 'package:fit_zone_manager/AI-WebSample/app_router.dart';

class DashboardPage extends StatelessWidget {
  const DashboardPage({super.key});
  @override
  Widget build(BuildContext context) => ListView(
    padding: const EdgeInsets.all(24),
    children: [
      Text('Welcome back!', style: Theme.of(context).textTheme.headlineMedium),
      const SizedBox(height: 8),
      const Text(
        'Keep your routine moving. Your workout feed uses a live demo API.',
      ),
      const SizedBox(height: 24),
      Card(
        child: ListTile(
          leading: const CircleAvatar(child: Icon(Icons.cloud_done_outlined)),
          title: const Text('Live API connected'),
          subtitle: const Text('Browse sample workouts or log a new one.'),
          trailing: const Icon(Icons.arrow_forward_ios),
          onTap: () =>
              Navigator.of(context)
                  .pushReplacementNamed(AppRoute.workouts.path),
        ),
      ),
    ],
  );
}
